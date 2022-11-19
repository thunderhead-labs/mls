package types

import "math/big"

type Burner interface {
  GetBurns(height uint64) error
  ConfirmBurns(height uint64) (*big.Int, error)
}
