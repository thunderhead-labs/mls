package types

import (
  "math/big"
)

type Oracle interface {
  GetBalances(height int64) (*big.Int, error)
}
