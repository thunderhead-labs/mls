package types

import (
  "fmt"
  "database/sql"
  "math/big"
  "context"

  "github.com/Mandala/go-log"

  "github.com/volatiletech/sqlboiler/v4/boil"

  mlsContract "github.com/thunderhead-labs/mls/contracts/mls"
  "github.com/thunderhead-labs/mls/models"

  ethereum "github.com/ethereum/go-ethereum"
  "github.com/ethereum/go-ethereum/ethclient"
  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/crypto"
)

type MLSConfig struct {
  MLSAddress string `json:"stflip_address"`
  RebaserAddress string `json:"rebaser_address"`
  RebaserABI string `json:"rebaser_abi"`
  RebaserPK string `json:"rebaser_pk"`
  PrimaryNode string `json:"primary_node"`
  SecondaryNode string `json:"secondary_node"`
  RewardShare float64 `json:"reward_share"`
  BurnerConfig interface{} `json:"burner_config"`
  MinterConfig interface{} `json:"minter_config"`
}

type MLS struct {
  Config *MLSConfig
  DB *sql.DB
  PrimaryNode *ethclient.Client
  MLSContract *mlsContract.MLS
  Ctx context.Context
  Logger *log.Logger
  Minter Minter
  Burner Burner
}

func NewMLS(ctx context.Context, config *MLSConfig, db *sql.DB, logger *log.Logger, minter Minter, burner Burner) *MLS {
  primaryNode, err := ethclient.DialContext(ctx, config.PrimaryNode)
  if err != nil {
    logger.Fatal(err)
  }

  contractAddress := common.HexToAddress(config.MLSAddress)
  instance, err := mlsContract.NewMLS(contractAddress, primaryNode)
  if err != nil {
    logger.Fatal(err)
  }

  return &MLS{
    Config: config,
    DB: db,
    PrimaryNode: primaryNode,
    MLSContract: instance,
    Ctx: ctx,
    Logger: logger,
    Minter: minter,
    Burner: burner,
    // nil,
  }
}

// if there is no state, initialize it from the current state of the MLSContract
func (m *MLS) InitializeState() {
  // create mls state
  count, err := models.States().Count(m.Ctx, m.DB)
  if err != nil {
    m.Logger.Fatal(err)
  }
  m.Logger.Info(fmt.Sprintf("Number of state objects: %d", count))
  if count == 1 {
    m.Logger.Info("State already initialized")
    return
  } else if count > 1 {
    m.Logger.Fatal("More than one state object found")
  }

  height, err := m.PrimaryNode.BlockNumber(m.Ctx)
  if err != nil {
    m.Logger.Fatal(err)
  }

  prev_rebase_factor, err := m.MLSContract.YamsScalingFactor(nil)
  if err != nil {
    m.Logger.Fatal(err)
  }

  underlying, err := m.MLSContract.InitSupply(nil)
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

  // create the state
  state := &models.State{
    ID: 1,
    Epoch: epoch.Int64(),
    PrevRebaseFactor: prev_rebase_factor.String(),
    Underlying: underlying.String(),
    Height: int64(height),
  }

  err = state.Insert(m.Ctx, m.DB, boil.Infer())
  if err != nil {
    m.Logger.Fatal(err)
  }
}

