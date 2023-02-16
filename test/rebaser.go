package test

import (
	"fmt"
	"math/big"

	mTypes "github.com/thunderhead-labs/mls/types"
	"github.com/thunderhead-labs/mls/utils"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
)

type RebaserConfig struct{}

type TestRebaser struct {
	MLS           *mTypes.MLS
	RebaserConfig *RebaserConfig
}

func NewRebaser(mls *mTypes.MLS, config *RebaserConfig) *TestRebaser {
	return &TestRebaser{
		MLS:           mls,
		RebaserConfig: config,
	}
}

func (r *TestRebaser) Rebase(height uint64) error {
	err := r.MLS.Minter.GetMints(height)
	if err != nil {
		return err
	}

	pendingMints, err := r.MLS.Minter.ConfirmMints(height)
	if err != nil {
		return err
	}

	err = r.MLS.Burner.GetBurns(height)
	if err != nil {
		return err
	}

	pendingBurns, err := r.MLS.Burner.ConfirmBurns(height)
	if err != nil {
		return err
	}

	offChainBalance, err := r.MLS.Oracle.GetBalances(height)
	if err != nil {
		return err
	}

	var state mTypes.State
	if err := r.MLS.CurrentTx.First(&state).Error; err != nil {
		r.MLS.Logger.Fatal(err)
	}

	contractUnderlying, err := r.MLS.MLSContract.InitSupply(&bind.CallOpts{
		BlockNumber: big.NewInt(int64(height)),
		From:        common.HexToAddress("0x0000000000000000000000000000000000000000"),
		Context:     r.MLS.Ctx,
	})
	if err != nil {
		return err
	}

	if contractUnderlying.Int64() == 0 {
		r.MLS.Logger.Info("Contract underlying is 0, skipping rebase")
		return nil
	}

	internalDecimals, err := r.MLS.MLSContract.InternalDecimals(&bind.CallOpts{
		BlockNumber: big.NewInt(int64(height)),
		From:        common.HexToAddress("0x0000000000000000000000000000000000000000"),
		Context:     r.MLS.Ctx,
	})
	if err != nil {
		return err
	}

	base, err := r.MLS.MLSContract.BASE(&bind.CallOpts{
		BlockNumber: big.NewInt(int64(height)),
		Context:     r.MLS.Ctx,
	})
	if err != nil {
		r.MLS.Logger.Info("Error getting contract base")
		return err
	}

	f := new(big.Int)
	f.Div(internalDecimals, base)

	b := big.Int(state.Underlying)
	// verify contract underlying matches state underlying state.Underlying == contractUnderlying.String()
	if b.String() != contractUnderlying.String() {
		r.MLS.Logger.Fatal(fmt.Sprintf("Contract underlying %s does not match state underlying %s, skipping rebase", contractUnderlying.String(), b.String()))
	}

	// calculate (offChainBalance + pendingMints - pendingBurns) * internalDecimals / contractUnderlying
	newRebaseFactor := big.NewInt(0)
	newRebaseFactor.Add(offChainBalance, pendingMints)
	newRebaseFactor.Sub(newRebaseFactor, pendingBurns)
	newRebaseFactor.Mul(newRebaseFactor, internalDecimals)
	newRebaseFactor.Div(newRebaseFactor, contractUnderlying)

	auth, err := bind.NewKeyedTransactorWithChainID(r.MLS.RebaserKey, big.NewInt(r.MLS.Config.ChainID))
	if err != nil {
		r.MLS.Logger.Info("Error creating rebaser transactor")
		return err
	}
	auth.Context = r.MLS.Ctx

	// TODO: use seperate rebaser contract

	tx, err := r.MLS.MLSContract.SetRebase(auth, big.NewInt(state.Epoch), newRebaseFactor)
	if err != nil {
		r.MLS.Logger.Info("Error setting rebase")
		return err
	}

	r.MLS.Logger.Info(fmt.Sprintf("Rebase tx sent: %s", tx.Hash().Hex()))

	decimals, err := r.MLS.MLSContract.Decimals(&bind.CallOpts{
		BlockNumber: big.NewInt(int64(height)),
		Context:     r.MLS.Ctx,
	})
	if err != nil {
		r.MLS.Logger.Info("Error getting contract decimals")
		return err
	}

	decimalsInt := new(big.Int)
	decimalsInt.Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	prevRebaseFactor := big.Int(state.PrevRebaseFactor)
	underlying := big.Int(state.Underlying)
	pendingMints = pendingMints.Div(pendingMints, decimalsInt)
	pendingBurns = pendingBurns.Div(pendingBurns, decimalsInt)
	offChainBalance = offChainBalance.Div(offChainBalance, decimalsInt)

	r.MLS.Logger.Send(fmt.Sprintf(`Rebasing with epoch %d
Previous rebase factor: %s
Underlying: %s
Pending mints: %s
Pending burns: %s
Offchain Balance %s
New Rebase Factor %s
Height %d
Tx Hash %s`, state.Epoch, prevRebaseFactor.String(), underlying.String(), pendingMints.String(), pendingBurns.String(), offChainBalance.String(), newRebaseFactor.String(), height, tx.Hash().Hex()))

	// wait for transaction to be mined
	_, err = bind.WaitMined(r.MLS.Ctx, r.MLS.NodeAggregator, tx)
	if err != nil {
		r.MLS.Logger.Info("Error waiting for rebase tx to be mined")
		return err
	}

	r.MLS.Logger.Info(fmt.Sprintf("Rebased to %d, tx %s, height %d", newRebaseFactor, tx.Hash().String(), height))

	state.PrevRebaseFactor = utils.BigInt(*newRebaseFactor)

	if err := r.MLS.CurrentTx.Save(&state).Error; err != nil {
		r.MLS.Logger.Fatal(err)
	}

	return nil
}
