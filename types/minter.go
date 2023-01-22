package types

import "math/big"

type Minter interface {
	GetMints(height uint64) error                 // update the underlying for new mints
	ConfirmMints(height uint64) (*big.Int, error) // return the amount that are still pending
}
