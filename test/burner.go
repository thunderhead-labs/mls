package test

import (
  mTypes "github.com/thunderhead-labs/mls/types"
  "github.com/thunderhead-labs/mls/models"
  "github.com/volatiletech/sqlboiler/v4/boil"
)

type BurnerConfig struct {
  BurnedPerBlock int64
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

  state.PendingBurns = int64(height*uint64(b.BurnerConfig.BurnedPerBlock))

  _, err = state.Update(b.MLS.Ctx, b.MLS.DB, boil.Whitelist("pending_burns"))
  if err != nil {
    return err
  }

  return nil
}

func (b *TestBurner) ConfirmBurns(height uint64) error {
  return nil
}
