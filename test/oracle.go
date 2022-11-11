package test

import (
  "math/big"

  "github.com/thunderhead-labs/mls/models"
  mTypes "github.com/thunderhead-labs/mls/types"
  "github.com/volatiletech/sqlboiler/v4/boil"
)

type OracleConfig struct {
  CreatedPerBlock int64
}

type TestOracle struct {
  MLS *mTypes.MLS
  OracleConfig *OracleConfig
}

func NewOracle(mls *mTypes.MLS, config *OracleConfig) (*TestOracle, error) {
  return &TestOracle{
    MLS: mls,
    OracleConfig: config,
  }, nil
}

func (o *TestOracle) GetBalances(height int64) (*big.Int, error) {
  return big.NewInt(height*o.OracleConfig.CreatedPerBlock), nil
}
