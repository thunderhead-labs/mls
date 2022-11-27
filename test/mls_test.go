package test 

import (
  mTypes "github.com/thunderhead-labs/mls/types"
  "github.com/thunderhead-labs/mls/models"

  "github.com/volatiletech/sqlboiler/v4/boil"

  "testing"
  "context"
  "math/big"

  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"
)

func TestMain(t *testing.T) {
  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()

  // in theory, it should rebase by +40 units every block
  burnerConfig := BurnerConfig{
    BurnedPerBlock: new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil),
  }

  minterConfig := MinterConfig{
    MintedPerBlock: new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil),
  }

  oracleConfig := OracleConfig{
    CreatedPerBlock: new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil),
  }

  minter := NewMinter(nil, &minterConfig)
  burner := NewBurner(nil, &burnerConfig)
  oracle := NewOracle(nil, &oracleConfig)

  config, err := SetupTestMLSEnvironment(ctx)
  if err != nil {
    t.Fatal(err)
  }

  logger := NewTestLogger(t)
  m := mTypes.NewMLS(ctx, config, logger, minter, burner, oracle)

  minter.MLS = m
  burner.MLS = m
  oracle.MLS = m

  t.Run("TestInit", func(t *testing.T) {
    m.InitializeState()
  })

  t.Run("TestRebase", func(t *testing.T) {
    auth := bind.NewKeyedTransactor(m.RebaserKey)
    auth.Context = m.Ctx

    tx, err := m.MLSContract.SetMinter(auth, common.HexToAddress(m.Config.RebaserAddress))
    if err != nil {
      t.Fatal(err)
    }

    a := new(big.Int).Mul(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil), big.NewInt(500))
    tx, err = m.MLSContract.Mint(auth, common.HexToAddress("0x0000000000000000000000000000000000000000"), a)
    if err != nil {
      t.Fatal(err)
    }

    state, err := models.States().One(m.Ctx, m.DB)
    if err != nil {
      t.Fatal(err)
    }

    state.Underlying = a.Mul(a, big.NewInt(1000000)).String() // yams are 100000 times more than fragments
    _, err = state.Update(m.Ctx, m.DB, boil.Infer())
    if err != nil {
      t.Fatal(err)
    }

    _, err = bind.WaitMined(m.Ctx, m.PrimaryNode, tx)
    if err != nil {
      t.Fatal(err)
    }

    currentBlock, err := m.PrimaryNode.BlockNumber(ctx)
    if err != nil {
      t.Fatal(err)
    }

    x, err := m.DB.BeginTx(ctx, nil)
    if err != nil {
      t.Fatal(err)
    }
    m.CurrentTx = x

    err = m.Rebase(currentBlock)
    if err != nil {
      t.Fatal(err)
    }

    err = m.CurrentTx.Commit()
    if err != nil {
      t.Fatal(err)
    }

    balance, err := m.MLSContract.BalanceOf(nil, common.HexToAddress("0x0000000000000000000000000000000000000000"))
    if err != nil {
      t.Fatal(err)
    }

    // correctBalance := (minterConfig.MintedPerBlock - burnerConfig.BurnedPerBlock + oracleConfig.CreatedPerBlock) * int64(currentBlock)
    correctBalance := new(big.Int).Mul(new(big.Int).Add(new(big.Int).Sub(minterConfig.MintedPerBlock, burnerConfig.BurnedPerBlock), oracleConfig.CreatedPerBlock), new(big.Int).SetUint64(currentBlock))

    if balance.Cmp(correctBalance) != 0 {
      t.Fatalf("Incorrect balance: %d, should be: %d", balance, correctBalance)
    } 
  })

  return
}
