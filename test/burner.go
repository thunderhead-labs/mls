package test

import (
	"math/big"

	mTypes "github.com/thunderhead-labs/mls/types"
)

type BurnerConfig struct {
	BurnedPerBlock *big.Int
}

type TestBurner struct {
	MLS          *mTypes.MLS
	BurnerConfig *BurnerConfig
}

func NewBurner(mls *mTypes.MLS, config *BurnerConfig) *TestBurner {
	return &TestBurner{
		MLS:          mls,
		BurnerConfig: config,
	}
}

func (b *TestBurner) GetBurns(height uint64) error {
	return nil
}

func (b *TestBurner) ConfirmBurns(height uint64) (*big.Int, error) {
	h := new(big.Int).SetUint64(height)
	return new(big.Int).Mul(h, b.BurnerConfig.BurnedPerBlock), nil
}
