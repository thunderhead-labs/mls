package test 

import (
  mTypes "github.com/thunderhead-labs/mls/types"
  "testing"
  "context"
)

func TestMain(t *testing.T) {
  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()

  mlsConfig := mTypes.MLSConfig{
    MLSAddress: common.Address{},
    RebaserAddress: common.Address{},
    RebaserPK: common.Address{},
    PrimaryNode: nil,
    SecondaryNode: nil,
    RewardShare: 0,
    EVMReorgProtection: 0,
    OffChainReorgProtection: 0,
    RebaseInterval: 0,
  }

  // in theory, it should rebase by +40 units every block
  burnerConfig := BurnerConfig{
    BurnedPerBlock: 10,
  }

  minterConfig := MinterConfig{
    MintedPerBlock: 20,
  }

  oracleConfig := OracleConfig{
    CreatedPerBlock: 30,
  }

  m, err := CreateTestMLS(t, ctx, mlsConfig, minterConfig, burnerConfig, oracleConfig)
  if err != nil {
    t.Fatal(err)
  }

  t.Run("TestInit", func(t *testing.T) {
    m.InitializeState()
  })

  t.Run("TestRebase", func(t *testing.T) {
    m.Rebase(1)
  })
}
