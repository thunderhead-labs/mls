package test

import (
  "math/big"

  mTypes "github.com/thunderhead-labs/mls/types"
  "github.com/thunderhead-labs/mls/models"
  "github.com/volatiletech/sqlboiler/v4/boil"
)

type BurnerConfig struct {
  BurnedPerBlock *big.Int
}

type TestBurner struct {
  MLS *mTypes.MLS
  BurnerConfig *BurnerConfig
}

func NewBurner(mls *mTypes.MLS, config *BurnerConfig) *TestBurner {
  return &TestBurner{
    MLS: mls,
    BurnerConfig: config,
  }
}

func (b *TestBurner) GetBurns(height uint64) error {
  state, err := models.States().One(b.MLS.Ctx, b.MLS.DB)
  if err != nil {
    return err
  }

  h := new(big.Int).SetUint64(height)
  state.PendingBurns = new(big.Int).Mul(h, b.BurnerConfig.BurnedPerBlock).String()

  _, err = state.Update(b.MLS.Ctx, b.MLS.DB, boil.Whitelist("pending_burns"))
  if err != nil {
    return err
  }

  return nil
}

func (b *TestBurner) ConfirmBurns(height uint64) error {
  return nil
}
