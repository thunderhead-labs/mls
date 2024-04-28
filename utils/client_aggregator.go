package utils

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/big"
	"reflect"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	consensusPercentage = 0.66
	retries             = 5
)

// ClientAggregator is a struct that aggregates multiple clients, and makes sure they are in consensus. Additionally, if one fails it can still return a response. Implements ClientInterface
type Client struct {
	Clients []*ethclient.Client
}

// NewClientAggregator creates a new ClientAggregator
func NewClientAggregator(clients []*ethclient.Client) *Client {
	return &Client{Clients: clients}
}

func (c *Client) aggregateError(params []interface{}, fns []interface{}) error {
	var e error
	i := 0

	for i < retries {
		e = func() error {
			errs := make([]error, 0)

			for _, fn := range fns {
				f := reflect.ValueOf(fn)
				if f.Kind() != reflect.Func {
					return errors.New("Not a function")
				}

				in := make([]reflect.Value, len(params))
				for k, param := range params {
					in[k] = reflect.ValueOf(param)
				}

				out := f.Call(in)

				if len(out) != 1 {
					return errors.New("Function does not return 1 value")
				}

				err := out[0].Interface()
				if err == nil {
					errs = append(errs, nil)
				} else {
					errs = append(errs, err.(error))
				}
			}

			// Iterate through the results and errors, if > 0.66 are the same and aren't nil, return that
			count := 0
			for _, err := range errs {
				if err == nil {
					count++
				}
			}

			if float64(count)/float64(len(errs)) > consensusPercentage {
				return nil
			} else {
				log.Println(errs)
				return errors.New("Could not reach consensus, or > 0.33 of the nodes failed")
			}
		}()

		if e == nil {
			return nil
		} else {
			i++
		}
	}

	return errors.New(fmt.Sprintf("Could not reach consensus, or > 0.33 of the nodes failed after %d retries", retries))
}

// Helper function that takes in a list of functions that return a single value, and returns a single value
func (c *Client) aggregateSingle(params []interface{}, fns []interface{}) (interface{}, error) {
	var res interface{}
	var e error
	i := 0

	for i < retries {
		res, e = func() (interface{}, error) {
			results := make([]interface{}, 0)
			errs := make([]error, 0)

			for _, fn := range fns {
				f := reflect.ValueOf(fn)
				if f.Kind() != reflect.Func {
					return nil, errors.New("Not a function")
				}

				in := make([]reflect.Value, len(params))
				for k, param := range params {
					in[k] = reflect.ValueOf(param)
				}

				out := f.Call(in)

				if len(out) != 2 {
					return nil, errors.New("Function does not return 2 values")
				}

				results = append(results, out[0].Interface())
				err := out[1].Interface()
				if err != nil {
					errs = append(errs, err.(error))
				} else {
					errs = append(errs, nil)
				}
			}

			// Iterate through the results and errors, if > 0.66 are the same and aren't nil, return that
			for i, res := range results {
				if res == nil || errs[i] != nil {
					continue
				}

				count := 0
				for _, res2 := range results {
					if reflect.DeepEqual(res, res2) {
						count++
					}
				}

				if float64(count)/float64(len(results)) > consensusPercentage {
					return res, nil
				}
			}

			// If we get here, we didn't have a consensus, so return the most common error
			log.Println(results)
			log.Println(errs)
			return nil, errors.New("Could not reach consensus, or > 0.33 of the nodes failed")
		}()

		if e == nil {
			return res, nil
		} else {
			i++
		}
	}

	return nil, errors.New(fmt.Sprintf("Could not reach consensus, or > 0.33 of the nodes failed after %d retries", retries))
}

// Helper function that takes in a list of functions that return two values, and returns two values
func (c *Client) aggregateDouble(params []interface{}, fns []interface{}) (interface{}, interface{}, error) {
	var res1 interface{}
	var res2 interface{}
	var e error
	i := 0

	for i < retries {
		res1, res2, e = func() (interface{}, interface{}, error) {
			results1 := make([]interface{}, 0)
			results2 := make([]interface{}, 0)
			errs := make([]error, 0)

			for _, fn := range fns {
				f := reflect.ValueOf(fn)
				if f.Kind() != reflect.Func {
					return nil, nil, errors.New("Not a function")
				}

				in := make([]reflect.Value, len(params))
				for k, param := range params {
					in[k] = reflect.ValueOf(param)
				}

				out := f.Call(in)

				if len(out) != 3 {
					return nil, nil, errors.New("Function does not return 3 values")
				}

				results1 = append(results1, out[0].Interface())
				results2 = append(results2, out[1].Interface())
				err := out[2].Interface()
				if err != nil {
					errs = append(errs, err.(error))
				} else {
					errs = append(errs, nil)
				}
			}

			// Iterate through the results and errors, if > 0.66 are the same and aren't nil, return that
			for _, res := range results1 {
				if res == nil {
					continue
				}

				count := 0
				for i, res2 := range results1 {
					if reflect.DeepEqual(res, res2) && reflect.DeepEqual(results2[i], results2[i]) {
						count++
					}
				}

				if float64(count)/float64(len(results1)) > consensusPercentage {
					return res, results2[count], nil
				}
			}

			// If we get here, we didn't have a consensus, so return the most common error
			log.Println(results1)
			log.Println(results2)
			log.Println(errs)
			return nil, nil, errors.New("Could not reach consensus, or > 0.33 of the nodes failed")
		}()

		if e == nil {
			return res1, res2, nil
		} else {
			i++
		}
	}

	return nil, nil, errors.New(fmt.Sprintf("Could not reach consensus, or > 0.33 of the nodes failed after %d retries", retries))
}

// Implement all the methods of ethclient.Client
func (c *Client) Close() {
	for _, client := range c.Clients {
		client.Close()
	}

	return
}

// ChainID retrieves the current chain ID for transaction replay protection.
func (c *Client) ChainID(ctx context.Context) (*big.Int, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.ChainID)
	}

	i, err := c.aggregateSingle([]interface{}{ctx}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*big.Int), err
}

// BlockNumber returns the most recent block number
func (c *Client) BlockNumber(ctx context.Context) (uint64, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.BlockNumber)
	}

	i, err := c.aggregateSingle([]interface{}{ctx}, fns)
	if err != nil {
		return 0, err
	}

	return i.(uint64), err
}

// FeeHistory retrvies the fee market history
// func (c *Client) FeeHistory(ctx context.Context, blockCount uint64, lastBlock *big.Int, rewardPercentiles []float64) (*ethereum.FeeHistory, error) {
// fns := make([]interface{}, 0)
//
// for _, client := range c.Clients {
// fns = append(fns, client.FeeHistory)
// }
//
// i, err := c.aggregateSingle([]interface{}{ctx, blockCount, lastBlock, rewardPercentiles}, fns)
// if err != nil {
// return nil, err
// }
//
// return i.(*ethereum.FeeHistory), err
// }

// NetworkID retrieves the current network ID
func (c *Client) NetworkID(ctx context.Context) (*big.Int, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.NetworkID)
	}

	i, err := c.aggregateSingle([]interface{}{ctx}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*big.Int), err
}

// PeerCount returns the number of p2p peers as reported by the net_peerCount method.
// func (c *Client) PeerCount(ctx context.Context) (uint64, error) {
// fns := make([]interface{}, 0)
//
// for _, client := range c.Clients {
// fns = append(fns, client.PeerCount)
// }
//
// i, err := c.aggregateSingle([]interface{}{ctx}, fns)
// if err != nil {
// return 0, err
// }
//
// return i.(uint64), err
// }

// SuggestGasTipCap retrieves the currently suggested gas tip cap to allow a timely
func (c *Client) SuggestGasTipCap(ctx context.Context) (*big.Int, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.SuggestGasTipCap)
	}

	i, err := c.aggregateSingle([]interface{}{ctx}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*big.Int), err
}

// TransactionSender retrieves the sender address of the given transaction.
func (c *Client) TransactionSender(ctx context.Context, tx *types.Transaction, block common.Hash, index uint) (common.Address, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.TransactionSender)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, tx, block, index}, fns)
	if err != nil {
		return common.Address{}, err
	}

	return i.(common.Address), err
}

// ChainReader methods

// BlockByHash returns the given full block.
func (c *Client) BlockByHash(ctx context.Context, hash common.Hash) (*types.Block, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.BlockByHash)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, hash}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*types.Block), err
}

// BlockByNumber returns a block from the current canonical chain. If number is nil, the
// latest known block is returned.
func (c *Client) BlockByNumber(ctx context.Context, number *big.Int) (*types.Block, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.BlockByNumber)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, number}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*types.Block), err
}

// HeaderByHash returns the block header with the given hash.
func (c *Client) HeaderByHash(ctx context.Context, hash common.Hash) (*types.Header, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.HeaderByHash)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, hash}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*types.Header), err
}

// HeaderByNumber returns a block header from the current canonical chain. If number is nil,
// the latest known header is returned.
func (c *Client) HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.HeaderByNumber)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, number}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*types.Header), err
}

// TransactionCount returns the total number of transactions in the given block.
func (c *Client) TransactionCount(ctx context.Context, blockHash common.Hash) (uint, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.TransactionCount)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, blockHash}, fns)
	if err != nil {
		return 0, err
	}

	return i.(uint), err
}

// TransactionInBlock returns a single transaction at index in the given block.
func (c *Client) TransactionInBlock(ctx context.Context, blockHash common.Hash, index uint) (*types.Transaction, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.TransactionInBlock)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, blockHash, index}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*types.Transaction), err
}

// TransactionReader methods

// TransactionByHash returns the transaction with the given hash.
func (c *Client) TransactionByHash(ctx context.Context, hash common.Hash) (*types.Transaction, bool, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.TransactionByHash)
	}

	i, j, err := c.aggregateDouble([]interface{}{ctx, hash}, fns)
	if err != nil {
		return nil, false, err
	}

	return i.(*types.Transaction), j.(bool), err
}

// TransactionReceipt returns the receipt of a transaction by transaction hash.
// Note that the receipt is not available for pending transactions.
func (c *Client) TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.TransactionReceipt)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, txHash}, fns)
	if err != nil {
		log.Println("TransactionReceipt error")
		return nil, err
	}

	log.Println("TransactionReceipt success", i, err)
	return i.(*types.Receipt), err
}

// ChainStateReader methods

// BalanceAt returns the wei balance of the given account.
func (c *Client) BalanceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (*big.Int, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.BalanceAt)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, account, blockNumber}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*big.Int), err
}

// StorageAt returns the value of key in the contract storage of the given account.
func (c *Client) StorageAt(ctx context.Context, account common.Address, key common.Hash, blockNumber *big.Int) ([]byte, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.StorageAt)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, account, key, blockNumber}, fns)
	if err != nil {
		return nil, err
	}

	return i.([]byte), err
}

// CodeAt returns the contract code of the given account.
func (c *Client) CodeAt(ctx context.Context, account common.Address, blockNumber *big.Int) ([]byte, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.CodeAt)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, account, blockNumber}, fns)
	if err != nil {
		return nil, err
	}

	return i.([]byte), err
}

// NonceAt returns the nonce of the given account.
func (c *Client) NonceAt(ctx context.Context, account common.Address, blockNumber *big.Int) (uint64, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.NonceAt)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, account, blockNumber}, fns)
	if err != nil {
		return 0, err
	}

	return i.(uint64), err
}

// ChainSyncReader methods

// SyncProgress retrieves the current progress of the sync algorithm. If there's
// no sync currently running, it returns nil.
func (c *Client) SyncProgress(ctx context.Context) (*ethereum.SyncProgress, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.SyncProgress)
	}

	i, err := c.aggregateSingle([]interface{}{ctx}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*ethereum.SyncProgress), err
}

// ContractCaller methods

// CallContract executes an Ethereum contract call with the specified data as the
// input.
func (c *Client) CallContract(ctx context.Context, msg ethereum.CallMsg, blockNumber *big.Int) ([]byte, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.CallContract)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, msg, blockNumber}, fns)
	if err != nil {
		return nil, err
	}

	return i.([]byte), err
}

// GasEstimator methods

// EstimateGas tries to estimate the gas needed to execute a specific transaction
// based on the past few blocks average gas usage.
func (c *Client) EstimateGas(ctx context.Context, msg ethereum.CallMsg) (uint64, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.EstimateGas)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, msg}, fns)
	if err != nil {
		return 0, err
	}

	return i.(uint64), err
}

// GasPricer methods

// SuggestGasPrice retrieves the currently suggested gas price to allow a timely
// execution of a transaction.
func (c *Client) SuggestGasPrice(ctx context.Context) (*big.Int, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.SuggestGasPrice)
	}

	i, err := c.aggregateSingle([]interface{}{ctx}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*big.Int), err
}

// LogFilterer methods

// FilterLogs executes a filter query.
func (c *Client) FilterLogs(ctx context.Context, q ethereum.FilterQuery) ([]types.Log, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.FilterLogs)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, q}, fns)
	if err != nil {
		return nil, err
	}

	return i.([]types.Log), err
}

// SubscribeFilterLogs creates a background log filtering operation, returning
// a subscription immediately, which can be used to stream the found events.
func (c *Client) SubscribeFilterLogs(ctx context.Context, q ethereum.FilterQuery, ch chan<- types.Log) (ethereum.Subscription, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.SubscribeFilterLogs)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, q, ch}, fns)
	if err != nil {
		return nil, err
	}

	return i.(ethereum.Subscription), err
}

// PendingContractCaller methods

// PendingCallContract executes an Ethereum contract call with the specified data as the
// input.
func (c *Client) PendingCallContract(ctx context.Context, msg ethereum.CallMsg) ([]byte, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.PendingCallContract)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, msg}, fns)
	if err != nil {
		return nil, err
	}

	return i.([]byte), err
}

// PendingStateReader methods

// PendingBalanceAt returns the wei balance of the given account in the pending state.
func (c *Client) PendingBalanceAt(ctx context.Context, account common.Address) (*big.Int, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.PendingBalanceAt)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, account}, fns)
	if err != nil {
		return nil, err
	}

	return i.(*big.Int), err
}

// PendingCodeAt returns the contract code of the given account in the pending state.
func (c *Client) PendingCodeAt(ctx context.Context, account common.Address) ([]byte, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.PendingCodeAt)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, account}, fns)
	if err != nil {
		return nil, err
	}

	return i.([]byte), err
}

// PendingNonceAt returns the nonce of the given account in the pending state.
func (c *Client) PendingNonceAt(ctx context.Context, account common.Address) (uint64, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.PendingNonceAt)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, account}, fns)
	if err != nil {
		return 0, err
	}

	return i.(uint64), err
}

// PendingStorageAt returns the storage of the given account at the given key in the pending state.
func (c *Client) PendingStorageAt(ctx context.Context, account common.Address, key common.Hash) ([]byte, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.PendingStorageAt)
	}

	i, err := c.aggregateSingle([]interface{}{ctx, account, key}, fns)
	if err != nil {
		return nil, err
	}

	return i.([]byte), err
}

// PendingTransactionCount returns the number of transactions in the pending state.
func (c *Client) PendingTransactionCount(ctx context.Context) (uint, error) {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.PendingTransactionCount)
	}

	i, err := c.aggregateSingle([]interface{}{ctx}, fns)
	if err != nil {
		return 0, err
	}

	return i.(uint), err
}

// TransactionSender methods

// SendTransaction injects the transaction into the pending pool for execution.
func (c *Client) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	fns := make([]interface{}, 0)

	for _, client := range c.Clients {
		fns = append(fns, client.SendTransaction)
	}

	err := c.aggregateError([]interface{}{ctx, tx}, fns)
	return err
}
