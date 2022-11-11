package types

import (
  "math/big"
)

type Oracle interface {
  GetBalances(height uint64) (*big.Int, error)
}
