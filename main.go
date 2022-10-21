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
  "github.com/Mandala/go-log"
)

var (
  logger = log.New(os.Stderr)
)

func NewMLS(ctx context.Context, config *types.MLSConfig, db *sql.DB) *types.MLS {
  // create mls state
  count, err := models.States().Count(ctx, db)
  if err != nil {
    logger.Fatal(err)
  }
  logger.Info(fmt.Sprintf("count: %d", count))

  primaryNode, err := ethclient.DialContext(ctx, config.PrimaryNode)
  if err != nil {
    logger.Fatal(err)
  }

  return &types.MLS{
    Config: config,
    DB: db,
    PrimaryNode: primaryNode,
    // nil,
  }
}

