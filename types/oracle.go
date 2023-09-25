package types

import (
	"math/big"

	substrateTypes "github.com/centrifuge/go-substrate-rpc-client/v4/types"
)

type Oracle interface {
	GetBalances(height uint64) (*big.Int, error)
	GetAllBalances(height uint64) ([]*big.Int, []*substrateTypes.AccountID, error) // specific function for mls-flip
}
