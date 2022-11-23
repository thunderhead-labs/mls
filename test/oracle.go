package test

import (
  "math/big"

  // "github.com/thunderhead-labs/mls/models"
  mTypes "github.com/thunderhead-labs/mls/types"
)

type OracleConfig struct {
  CreatedPerBlock *big.Int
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
  h := new(big.Int).SetUint64(height)

  // state, err := models.States().One(o.MLS.Ctx, o.MLS.DB)
  // if err != nil {
    // return nil, err
  // }
//
  // state.Underlying = new(big.Int).Mul(h, o.OracleConfig.CreatedPerBlock)
//
  return new(big.Int).Mul(h, o.OracleConfig.CreatedPerBlock), nil
}
