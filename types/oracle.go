package types

import (
	"math/big"
)

type Oracle interface {
	GetBalances(height uint64) (*big.Int, error)
	GetAllBalances(height uint64) ([]*big.Int, [][32]byte, error) // specific function for mls-flip
}
