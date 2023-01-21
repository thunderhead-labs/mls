package types

import (
  "fmt"
  "math/big"
  "math"
  "context"
  "crypto/ecdsa"
  "time"

  mlsContract "github.com/thunderhead-labs/mls/contracts/mls"
  "github.com/thunderhead-labs/mls/utils"

  ethereum "github.com/ethereum/go-ethereum"
  "github.com/ethereum/go-ethereum/ethclient"
  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/crypto"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"

  "gorm.io/gorm"
  "gorm.io/driver/sqlite"

  "github.com/cheggaaa/pb/v3"
)

type MLSConfig struct {
  MLSAddress string `json:"mls_address"` // address of the main MLS contract (YamV3 fork, ../contracts/MLS.sol)
  RebaserAddress string `json:"rebaser_address"` // address of the Rebaser contract (../contracts/Rebaser.sol
  RebaserPK string `json:"rebaser_pk"` // private key of the rebaser (for signing transactions)
  PrimaryNode string `json:"primary_node"` // primary node to query EVM chain information
  SecondaryNode string `json:"secondary_node"` // secondary node to query EVM chain information (currently unused)
  RewardShare float64 `json:"reward_share"` // percentage of rewards to split
  EVMReorgProtection int64 `json:"evm_reorg_protection"` // number of blocks before head that will be used as the latest block
  OffchainReorgProtection int64 `json:"offchain_reorg_protection"` // reorg protection for the offchain chain
  RebaseInterval int64 `json:"rebase_interval"` // number of blocks between rebase events
  DBPath string `json:"db_path"` // path to the database
  ChainID int64 `json:"chain_id"` // chain id of the EVM chain
}

type MLS struct {
  Config *MLSConfig
  DB *gorm.DB
  PrimaryNode *ethclient.Client
  MLSContract *mlsContract.MLS
  Ctx context.Context
  Logger Logger
  Minter Minter
  Burner Burner
  Oracle Oracle
  RebaserKey *ecdsa.PrivateKey
  CurrentTx *gorm.DB
}


type State struct {
  gorm.Model
  Height int64 `gorm:"not null"`
  // both should be stored as strings to avoid precision loss
  PrevRebaseFactor utils.BigInt `gorm:"not null;type:string"`
  Underlying utils.BigInt `gorm:"not null;type:string"`
  Epoch int64 `gorm:"not null"`
}


// create new MLS instance
func NewMLS(ctx context.Context, config *MLSConfig, logger Logger, minter Minter, burner Burner, oracle Oracle) *MLS {
  logger.Info("Opening MLS database at " + config.DBPath)
  db, err := gorm.Open(sqlite.Open(config.DBPath), nil)
  if err != nil {
    logger.Fatal(err)
  }

  primaryNode, err := ethclient.DialContext(ctx, config.PrimaryNode)
  if err != nil {
    logger.Fatal(err)
  }

  contractAddress := common.HexToAddress(config.MLSAddress)
  instance, err := mlsContract.NewMLS(contractAddress, primaryNode)
  if err != nil {
    logger.Fatal(err)
  }

  rebaserKey := crypto.ToECDSAUnsafe(common.FromHex(config.RebaserPK))

  return &MLS{
    Config: config,
    DB: db,
    PrimaryNode: primaryNode,
    MLSContract: instance,
    Ctx: ctx,
    Logger: logger,
    Minter: minter,
    Burner: burner,
    Oracle: oracle,
    RebaserKey: rebaserKey,
  }
}

// if there is no state, initialize it from the current state of the MLSContract
func (m *MLS) InitializeState() {
  m.CurrentTx = m.DB.Begin()

  if err := m.CurrentTx.AutoMigrate(&State{}); err != nil {
    m.Logger.Fatal(err)
  }

  var count int64
  if err := m.CurrentTx.Model(&State{}).Count(&count).Error ; err != nil {
    m.Logger.Fatal(err)
  }

  m.Logger.Info(fmt.Sprintf("Number of state objects: %d", count))
  if count == 1 {
    m.Logger.Info("State already initialized")
    if err := m.CurrentTx.Commit().Error ; err != nil {
      m.Logger.Fatal(err)
    }
    return
  } else if count > 1 {
    m.Logger.Fatal("More than one state object found")
  } 

  h, err := m.PrimaryNode.BlockNumber(m.Ctx)
  if err != nil {
    m.Logger.Fatal(err)
  }
  h = h - uint64(m.Config.EVMReorgProtection)

  // last rebase
  height := h - (h % uint64(m.Config.RebaseInterval))

  opts := &bind.CallOpts{
    BlockNumber: big.NewInt(int64(height)),
    From: common.HexToAddress("0x0000000000000000000000000000000000000000"),
    Context: m.Ctx,
  }

  prev_rebase_factor, err := m.MLSContract.YamsScalingFactor(opts)
  if err != nil {
    m.Logger.Fatal(err)
  }

  underlying, err := m.MLSContract.InitSupply(opts)
  if err != nil {
    m.Logger.Fatal(err)
  }

  var epoch *big.Int = big.NewInt(0)
  eventSignature := []byte("Rebase(uint256,uint256,uint256)")
  eventHash := crypto.Keccak256Hash(eventSignature)

  // get the last setRebase event
  contractAddress := common.HexToAddress(m.Config.MLSAddress)

  query := ethereum.FilterQuery{
    FromBlock: big.NewInt(0),
    ToBlock: big.NewInt(int64(height)),
    Addresses: []common.Address{contractAddress},
    Topics: [][]common.Hash{
      []common.Hash{eventHash},
    },
  }

  logs, err := m.PrimaryNode.FilterLogs(m.Ctx, query)
  if err != nil {
    m.Logger.Fatal(err)
  }
  // reverse the logs so we get the most recent one
  for i, j := 0, len(logs)-1; i < j; i, j = i+1, j-1 {
    logs[i], logs[j] = logs[j], logs[i]
  }

  if len(logs) == 0 {
    m.Logger.Info("No rebase events found, initializing empty contract")
  } else {
    for _, vLog := range logs {
      event, err := m.MLSContract.ParseRebase(vLog)
      if err != nil {
        m.Logger.Fatal(err)
      }

      epoch = event.Epoch
      break
    }
  }

  m.Logger.Info(fmt.Sprintf("Initializing state with epoch %d, prev_rebase_factor %d, underlying %s, height %d", epoch, prev_rebase_factor, underlying.String(), height))


  state := State{
    Height: int64(height),
    PrevRebaseFactor: utils.BigInt(*prev_rebase_factor),
    Underlying: utils.BigInt(*underlying),
    Epoch: epoch.Int64(),
  }

  if err := m.CurrentTx.Create(&state).Error ; err != nil {
    m.Logger.Fatal(err)
  }

  if err := m.CurrentTx.Commit().Error ; err != nil {
    m.Logger.Fatal(err)
  }
}

// main loop
func (m *MLS) Start() {
  var state State
  m.DB.First(&state)

  m.Logger.Info(fmt.Sprintf("Starting MLS at epoch %d, prev_rebase_factor %v, underlying %v, height %d", state.Epoch, big.Int(state.PrevRebaseFactor), big.Int(state.Underlying), state.Height))

  height, err := m.PrimaryNode.BlockNumber(m.Ctx)
  if err != nil {
    m.Logger.Fatal(err)
  }

  s := int64(height) - m.Config.EVMReorgProtection
  // bar := progressbar.NewOptions(int((s + m.Config.RebaseInterval - s % m.Config.RebaseInterval) - s),
    // progressbar.OptionSetDescription("Waiting for next rebase..."),
  // )
  bar := pb.StartNew(int((s + m.Config.RebaseInterval - s % m.Config.RebaseInterval) - s))
  bar.SetWidth(100)

  // start the minter
  for {
    p := height
    // get latest chain height
    height, err = m.PrimaryNode.BlockNumber(m.Ctx)
    if err != nil {
      m.Logger.Fatal(err)
    }

    bar.Add(int(height - p))

    // if the rebaser is behind it will do 5 rebases
    // targetHeight := state.Height + m.Config.RebaseInterval
    // m.Logger.Info(fmt.Sprintf("Current height: %d, Next rebase at %d", height, targetHeight + m.Config.EVMReorgProtection))
    // if targetHeight <= int64(height) - m.Config.EVMReorgProtection {
      // err := m.Rebase(uint64(targetHeight))
      // if err != nil {
        // m.Logger.Fatal(err)
      // }
      // state.Epoch += 1
      // state.Height = targetHeight
      // _, err = state.Update(m.Ctx, m.DB, boil.Infer())
      // if err != nil {
        // m.Logger.Fatal(err)
      // }
    // }

    // if the rebaser is behind it will only do the latest rebase
    safeHeight := int64(height) - m.Config.EVMReorgProtection
    if safeHeight % m.Config.RebaseInterval == 0 {
      bar.Finish()

      m.CurrentTx = m.DB.Begin()

      err = m.Rebase(uint64(safeHeight))
      if err != nil {
        m.Logger.Fatal(err)
      }

      if err := m.CurrentTx.First(&state).Error ; err != nil {
        m.Logger.Fatal(err)
      }
      state.Height = safeHeight
      state.Epoch += 1
      if err := m.CurrentTx.Save(&state).Error ; err != nil {
        m.Logger.Fatal(err)
      }

      if err := m.CurrentTx.Commit().Error ; err != nil {
        m.Logger.Fatal(err)
      }

      m.Logger.Info("Waiting for next rebase...")
      bar = pb.StartNew(int(m.Config.RebaseInterval))
      bar.SetWidth(100)
    } 

    time.Sleep(1 * time.Second)
  }
}

func (m *MLS) Rebase(height uint64) error {
  err := m.Minter.GetMints(height)
  if err != nil {
    m.Logger.Info("Failed to get mints")
    return err
  }

  pendingMints, err := m.Minter.ConfirmMints(height)
  if err != nil {
    m.Logger.Info("Failed to confirm mints")
    return err
  }

  err = m.Burner.GetBurns(height)
  if err != nil {
    m.Logger.Info("Failed to get burns")
    return err
  }

  pendingBurns, err := m.Burner.ConfirmBurns(height)
  if err != nil {
    m.Logger.Info("Failed to confirm burns")
    return err
  }

  offChainBalance, err := m.Oracle.GetBalances(height)
  if err != nil {
    m.Logger.Info("Error getting balances from oracle")
    return err
  }

  var state State
  if err := m.CurrentTx.First(&state).Error ; err != nil {
    m.Logger.Fatal(err)
  }

  contractUnderlying, err := m.MLSContract.InitSupply(&bind.CallOpts{
    BlockNumber: big.NewInt(int64(height)),
    From: common.HexToAddress("0x0000000000000000000000000000000000000000"),
    Context: m.Ctx,
  })
  if err != nil {
    m.Logger.Info("Error getting contract underlying")
    return err
  }

  if contractUnderlying.Int64() == 0 {
    m.Logger.Info("Contract underlying is 0, skipping rebase")
    return nil
  }

  internalDecimals, err := m.MLSContract.InternalDecimals(&bind.CallOpts{
    BlockNumber: big.NewInt(int64(height)),
    From: common.HexToAddress("0x0000000000000000000000000000000000000000"),
    Context: m.Ctx,
  })
  if err != nil {
    return err
  }

  base, err := m.MLSContract.BASE(&bind.CallOpts{
    BlockNumber: big.NewInt(int64(height)),
    Context: m.Ctx,
  })
  if err != nil {
    m.Logger.Info("Error getting contract base")
    return err
  }

  f := new(big.Int)
  f.Div(internalDecimals, base)

  b := big.Int(state.Underlying)
  // verify contract underlying matches state underlying state.Underlying == contractUnderlying.String()
  if b.String() != contractUnderlying.String(){
    m.Logger.Fatal(fmt.Sprintf("Contract underlying %s does not match state underlying %s, skipping rebase", contractUnderlying.String(), b.String()))
  }

  // calculate (offChainBalance + pendingMints - pendingBurns) * internalDecimals / contractUnderlying
  newRebaseFactor := big.NewInt(0)
  newRebaseFactor.Add(offChainBalance, pendingMints)
  newRebaseFactor.Sub(newRebaseFactor, pendingBurns)
  newRebaseFactor.Mul(newRebaseFactor, internalDecimals)
  newRebaseFactor.Div(newRebaseFactor, contractUnderlying)

  m.Logger.Info(fmt.Sprintf("Rebasing with epoch %d, prev_rebase_factor %v, underlying %v, contractUnderlying %s, pendingMints %s, pendingBurns %s, newRebaseFactor %s, offchain balance %s, height %d", state.Epoch, big.Int(state.PrevRebaseFactor), big.Int(state.Underlying), contractUnderlying, pendingMints.String(), pendingBurns.String(), newRebaseFactor.String(), offChainBalance.String(), height))

  auth, err := bind.NewKeyedTransactorWithChainID(m.RebaserKey, big.NewInt(m.Config.ChainID))
  if err != nil {
    m.Logger.Info("Error creating rebaser transactor")
    return err
  }
  auth.Context = m.Ctx

  // TODO: use seperate rebaser contract

  tx, err := m.MLSContract.SetRebase(auth, big.NewInt(state.Epoch), newRebaseFactor)
  if err != nil {
    m.Logger.Info("Error setting rebase")
    return err
  }

  m.Logger.Info(fmt.Sprintf("Rebase tx sent: %s", tx.Hash().Hex()))

  decimals, err := m.MLSContract.Decimals(&bind.CallOpts{
    BlockNumber: big.NewInt(int64(height)),
    Context: m.Ctx,
  })
  if err != nil {
    m.Logger.Info("Error getting contract decimals")
    return err
  }

  decimalsInt := big.NewInt(int64(decimals))
  prevRebaseFactor := big.Int(state.PrevRebaseFactor)
  underlying := big.Int(state.Underlying)
  pendingMints = pendingMints.Div(pendingMints, decimalsInt)
  pendingBurns = pendingBurns.Div(pendingBurns, decimalsInt)
  offChainBalance = offChainBalance.Div(offChainBalance, decimalsInt)

  m.Logger.Send(fmt.Sprintf(`Rebasing with epoch %d
Previous rebase factor: %v
Underlying: %v
Pending mints: %s
Pending burns: %s
Offchain Balance %s
New Rebase Factor %s
Height %d
Tx Hash %s`, state.Epoch, prevRebaseFactor, underlying, pendingMints.String(), pendingBurns.String(), offChainBalance.String(), newRebaseFactor.String(), height, tx.Hash().Hex()))

  // wait for transaction to be mined
  _, err = bind.WaitMined(m.Ctx, m.PrimaryNode, tx)
  if err != nil {
    m.Logger.Info("Error waiting for rebase tx to be mined")
    return err
  }

  m.Logger.Info(fmt.Sprintf("Rebased to %d, tx %s, height %d", newRebaseFactor, tx.Hash().String(), height))

  state.PrevRebaseFactor = utils.BigInt(*newRebaseFactor)

  if err := m.CurrentTx.Save(&state).Error ; err != nil {
    m.Logger.Fatal(err)
  }

  return nil
}
