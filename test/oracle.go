package test

import (
  "math/big"

  mTypes "github.com/thunderhead-labs/mls/types"
)

type OracleConfig struct {
  CreatedPerBlock int64
}

type TestOracle struct {
  MLS *mTypes.MLS
  OracleConfig *OracleConfig
}

func NewOracle(mls *mTypes.MLS, config *OracleConfig) (*TestOracle) {
  return &TestOracle{
    MLS: mls,
    OracleConfig: config,
  }
}

func (o *TestOracle) GetBalances(height uint64) (*big.Int, error) {
  return big.NewInt(int64(height) * o.OracleConfig.CreatedPerBlock), nil
}
