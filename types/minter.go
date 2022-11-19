package types

import "math/big"

type Minter interface {
  GetMints(height uint64) error
  ConfirmMints(height uint64) (*big.Int, error)
}
