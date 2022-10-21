package types

import (
  "database/sql"
  "github.com/ethereum/go-ethereum/ethclient"
)

type MLS struct {
  Config *MLSConfig
  DB *sql.DB
  PrimaryNode *ethclient.Client
  // Minter Minter
}
