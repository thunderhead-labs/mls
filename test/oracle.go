package test

import (
	"math/big"

	mTypes "github.com/thunderhead-labs/mls/types"

	substrateTypes "github.com/centrifuge/go-substrate-rpc-client/v4/types"
)

type OracleConfig struct {
	CreatedPerBlock *big.Int
}

type TestOracle struct {
	MLS          *mTypes.MLS
	OracleConfig *OracleConfig
}

func NewOracle(mls *mTypes.MLS, config *OracleConfig) *TestOracle {
	return &TestOracle{
		MLS:          mls,
		OracleConfig: config,
	}
}

func (o *TestOracle) GetBalances(height uint64) (*big.Int, error) {
	h := new(big.Int).SetUint64(height)

	return new(big.Int).Mul(h, o.OracleConfig.CreatedPerBlock), nil
}

func (o *TestOracle) GetAllBalances(height uint64) ([]*big.Int, []*substrateTypes.AccountID, error) {
	h := new(big.Int).SetUint64(height)

	amounts := []*big.Int{
		new(big.Int).Mul(h, o.OracleConfig.CreatedPerBlock),
		new(big.Int).Mul(h, o.OracleConfig.CreatedPerBlock),
		new(big.Int).Mul(h, o.OracleConfig.CreatedPerBlock),
	}

	addresses := []*substrateTypes.AccountID{
		{},
		{},
		{},
	}

	return amounts, addresses, nil
}
