package test

import (
  "math/big"

  mTypes "github.com/thunderhead-labs/mls/types"
  "github.com/thunderhead-labs/mls/models"
  "github.com/volatiletech/sqlboiler/v4/boil"
)

type MinterConfig struct {
  MintedPerBlock *big.Int
}

type TestMinter struct {
  MLS *mTypes.MLS
  MinterConfig *MinterConfig
}

func NewMinter(mls *mTypes.MLS, config *MinterConfig) *TestMinter {
  return &TestMinter{
    MLS: mls,
    MinterConfig: config,
  }
}

func (m *TestMinter) GetMints(height uint64) error {
  state, err := models.States().One(m.MLS.Ctx, m.MLS.DB)
  if err != nil {
    return err
  }

  h := new(big.Int).SetUint64(height)
  state.PendingMints = new(big.Int).Mul(h, m.MinterConfig.MintedPerBlock).String()

  _, err = state.Update(m.MLS.Ctx, m.MLS.DB, boil.Whitelist("pending_mints"))
  if err != nil {
    return err
  }

  return nil
}

func (m *TestMinter) ConfirmMints(height uint64) error {
  return nil
}
