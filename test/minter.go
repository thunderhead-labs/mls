package test

import (
	"math/big"

	mTypes "github.com/thunderhead-labs/mls/types"
)

type MinterConfig struct {
	MintedPerBlock *big.Int
}

type TestMinter struct {
	MLS          *mTypes.MLS
	MinterConfig *MinterConfig
}

func NewMinter(mls *mTypes.MLS, config *MinterConfig) *TestMinter {
	return &TestMinter{
		MLS:          mls,
		MinterConfig: config,
	}
}

func (m *TestMinter) GetMints(height uint64) error {
	return nil
}

func (m *TestMinter) ConfirmMints(height uint64) (*big.Int, error) {
	h := new(big.Int).SetUint64(height)
	return new(big.Int).Mul(h, m.MinterConfig.MintedPerBlock), nil
}
