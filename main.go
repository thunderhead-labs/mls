package mls

import (
  "context"
  "database/sql"
  _ "github.com/mattn/go-sqlite3"
  "os"
  "fmt"

  "github.com/ethereum/go-ethereum/ethclient"

  "github.com/thunderhead-labs/mls/models"
  "github.com/thunderhead-labs/mls/types"
  "github.com/thunderhead-labs/mls/contracts"
  "github.com/Mandala/go-log"
)

var (
  logger = log.New(os.Stderr)
)

func NewMLS(ctx context.Context, config *types.MLSConfig, db *sql.DB) *types.MLS {
  primaryNode, err := ethclient.DialContext(ctx, config.PrimaryNode)
  if err != nil {
    logger.Fatal(err)
  }

  instance, err := contracts.NewMLS(config.MLSContract, primaryNode)
  if err != nil {
    logger.Fatal(err)
  }

  return &types.MLS{
    Config: config,
    DB: db,
    PrimaryNode: primaryNode,
    MLSContract: instance,
    ctx: ctx,
    logger: logger,
    // nil,
  }
}

