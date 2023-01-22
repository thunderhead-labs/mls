package types

import "math/big"

type Burner interface {
	GetBurns(height uint64) error                 // register the burns in the database and update the state
	ConfirmBurns(height uint64) (*big.Int, error) // confirmt the burns, and return the amount still pending
}
