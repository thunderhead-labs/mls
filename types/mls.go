package types

import (
  "fmt"
  "database/sql"
  "math/big"
  "context"

  "github.com/volatiletech/sqlboiler/v4/boil"

  "github.com/Mandala/go-log"

  "github.com/thunderhead-labs/mls/contracts"
  "github.com/thunderhead-labs/mls/models"

  ethereum "github.com/ethereum/go-ethereum"
  "github.com/ethereum/go-ethereum/ethclient"
  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/crypto"
)

type MLS struct {
  Config *MLSConfig
  DB *sql.DB
  PrimaryNode *ethclient.Client
  MLSContract *contracts.MLS
  ctx context.Context
  logger *log.Logger
  // nil,
}

// if there is no state, initialize it from the current state of the MLSContract
func (m *MLS) InitializeState() {
  // create mls state
  count, err := models.States().Count(m.ctx, m.DB)
  if err != nil {
    m.logger.Fatal(err)
  }
  m.logger.Info(fmt.Sprintf("Number of state objects: %d", count))
  if count == 1 {
    m.logger.Info("State already initialized")
    return
  } else if count > 1 {
    m.logger.Fatal("More than one state object found")
  }

  height, err := m.PrimaryNode.BlockNumber(m.ctx)
  if err != nil {
    m.logger.Fatal(err)
  }

  prev_rebase_factor, err := m.MLSContract.YamsScalingFactor(nil)
  if err != nil {
    m.logger.Fatal(err)
  }

  underlying, err := m.MLSContract.InitSupply(nil)
  if err != nil {
    m.logger.Fatal(err)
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

  logs, err := m.PrimaryNode.FilterLogs(m.ctx, query)
  if err != nil {
    m.logger.Fatal(err)
  }
  if len(logs) == 0 {
    m.logger.Info("No rebase events found, initializing empty contract")
  } else {
    for _, vLog := range logs {
      event, err := m.MLSContract.ParseRebase(vLog)
      if err != nil {
        m.logger.Fatal(err)
      }

      epoch = event.Epoch
      break
    }
  }

  // create the state
  state := &models.State{
    ID: 1,
    Epoch: epoch.Int64(),
    PrevRebaseFactor: prev_rebase_factor.Int64(),
    Underlying: underlying.Int64(),
    Height: int64(height),
  }

  err = state.Insert(m.ctx, m.DB, boil.Infer())
  if err != nil {
    m.logger.Fatal(err)
  }
}

