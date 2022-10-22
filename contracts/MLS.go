// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// MLSMetaData contains all meta data concerning the MLS contract.
var MLSMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"refundee\",\"type\":\"address\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldBurner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newBurner\",\"type\":\"address\"}],\"name\":\"NewBurner\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldGov\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newGov\",\"type\":\"address\"}],\"name\":\"NewGov\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldMinter\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newMinter\",\"type\":\"address\"}],\"name\":\"NewMinter\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldPendingGov\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newPendingGov\",\"type\":\"address\"}],\"name\":\"NewPendingGov\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldRebaser\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newRebaser\",\"type\":\"address\"}],\"name\":\"NewRebaser\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"epoch\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"prevYamsScalingFactor\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newYamsScalingFactor\",\"type\":\"uint256\"}],\"name\":\"Rebase\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"BASE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DOMAIN_TYPEHASH\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PERMIT_TYPEHASH\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_acceptGov\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"burner_\",\"type\":\"address\"}],\"name\":\"_setBurner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"minter_\",\"type\":\"address\"}],\"name\":\"_setMinter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pendingGov_\",\"type\":\"address\"}],\"name\":\"_setPendingGov\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"rebaser_\",\"type\":\"address\"}],\"name\":\"_setRebaser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"who\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"who\",\"type\":\"address\"}],\"name\":\"balanceOfUnderlying\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"refundee\",\"type\":\"address\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"burner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"fragmentToYam\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"status\",\"type\":\"bool\"}],\"name\":\"freeze\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"frozen\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gov\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"govTransferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name_\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol_\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"decimals_\",\"type\":\"uint8\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name_\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol_\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"decimals_\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"initial_owner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"initTotalSupply_\",\"type\":\"uint256\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"internalDecimals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"maxScalingFactor\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minter\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingGov\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"epoch\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"indexDelta\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"positive\",\"type\":\"bool\"}],\"name\":\"rebase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rebaser\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"rescueTokens\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"epoch\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"setRebase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"yam\",\"type\":\"uint256\"}],\"name\":\"yamToFragment\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"yamsScalingFactor\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// MLSABI is the input ABI used to generate the binding from.
// Deprecated: Use MLSMetaData.ABI instead.
var MLSABI = MLSMetaData.ABI

// MLS is an auto generated Go binding around an Ethereum contract.
type MLS struct {
	MLSCaller     // Read-only binding to the contract
	MLSTransactor // Write-only binding to the contract
	MLSFilterer   // Log filterer for contract events
}

// MLSCaller is an auto generated read-only Go binding around an Ethereum contract.
type MLSCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MLSTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MLSTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MLSFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MLSFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MLSSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MLSSession struct {
	Contract     *MLS              // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MLSCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MLSCallerSession struct {
	Contract *MLSCaller    // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// MLSTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MLSTransactorSession struct {
	Contract     *MLSTransactor    // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MLSRaw is an auto generated low-level Go binding around an Ethereum contract.
type MLSRaw struct {
	Contract *MLS // Generic contract binding to access the raw methods on
}

// MLSCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MLSCallerRaw struct {
	Contract *MLSCaller // Generic read-only contract binding to access the raw methods on
}

// MLSTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MLSTransactorRaw struct {
	Contract *MLSTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMLS creates a new instance of MLS, bound to a specific deployed contract.
func NewMLS(address common.Address, backend bind.ContractBackend) (*MLS, error) {
	contract, err := bindMLS(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MLS{MLSCaller: MLSCaller{contract: contract}, MLSTransactor: MLSTransactor{contract: contract}, MLSFilterer: MLSFilterer{contract: contract}}, nil
}

// NewMLSCaller creates a new read-only instance of MLS, bound to a specific deployed contract.
func NewMLSCaller(address common.Address, caller bind.ContractCaller) (*MLSCaller, error) {
	contract, err := bindMLS(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MLSCaller{contract: contract}, nil
}

// NewMLSTransactor creates a new write-only instance of MLS, bound to a specific deployed contract.
func NewMLSTransactor(address common.Address, transactor bind.ContractTransactor) (*MLSTransactor, error) {
	contract, err := bindMLS(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MLSTransactor{contract: contract}, nil
}

// NewMLSFilterer creates a new log filterer instance of MLS, bound to a specific deployed contract.
func NewMLSFilterer(address common.Address, filterer bind.ContractFilterer) (*MLSFilterer, error) {
	contract, err := bindMLS(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MLSFilterer{contract: contract}, nil
}

// bindMLS binds a generic wrapper to an already deployed contract.
func bindMLS(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MLSMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MLS *MLSRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MLS.Contract.MLSCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MLS *MLSRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MLS.Contract.MLSTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MLS *MLSRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MLS.Contract.MLSTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MLS *MLSCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MLS.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MLS *MLSTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MLS.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MLS *MLSTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MLS.Contract.contract.Transact(opts, method, params...)
}

// BASE is a free data retrieval call binding the contract method 0xec342ad0.
//
// Solidity: function BASE() view returns(uint256)
func (_MLS *MLSCaller) BASE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "BASE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BASE is a free data retrieval call binding the contract method 0xec342ad0.
//
// Solidity: function BASE() view returns(uint256)
func (_MLS *MLSSession) BASE() (*big.Int, error) {
	return _MLS.Contract.BASE(&_MLS.CallOpts)
}

// BASE is a free data retrieval call binding the contract method 0xec342ad0.
//
// Solidity: function BASE() view returns(uint256)
func (_MLS *MLSCallerSession) BASE() (*big.Int, error) {
	return _MLS.Contract.BASE(&_MLS.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_MLS *MLSCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_MLS *MLSSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _MLS.Contract.DOMAINSEPARATOR(&_MLS.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_MLS *MLSCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _MLS.Contract.DOMAINSEPARATOR(&_MLS.CallOpts)
}

// DOMAINTYPEHASH is a free data retrieval call binding the contract method 0x20606b70.
//
// Solidity: function DOMAIN_TYPEHASH() view returns(bytes32)
func (_MLS *MLSCaller) DOMAINTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "DOMAIN_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINTYPEHASH is a free data retrieval call binding the contract method 0x20606b70.
//
// Solidity: function DOMAIN_TYPEHASH() view returns(bytes32)
func (_MLS *MLSSession) DOMAINTYPEHASH() ([32]byte, error) {
	return _MLS.Contract.DOMAINTYPEHASH(&_MLS.CallOpts)
}

// DOMAINTYPEHASH is a free data retrieval call binding the contract method 0x20606b70.
//
// Solidity: function DOMAIN_TYPEHASH() view returns(bytes32)
func (_MLS *MLSCallerSession) DOMAINTYPEHASH() ([32]byte, error) {
	return _MLS.Contract.DOMAINTYPEHASH(&_MLS.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_MLS *MLSCaller) PERMITTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "PERMIT_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_MLS *MLSSession) PERMITTYPEHASH() ([32]byte, error) {
	return _MLS.Contract.PERMITTYPEHASH(&_MLS.CallOpts)
}

// PERMITTYPEHASH is a free data retrieval call binding the contract method 0x30adf81f.
//
// Solidity: function PERMIT_TYPEHASH() view returns(bytes32)
func (_MLS *MLSCallerSession) PERMITTYPEHASH() ([32]byte, error) {
	return _MLS.Contract.PERMITTYPEHASH(&_MLS.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner_, address spender) view returns(uint256)
func (_MLS *MLSCaller) Allowance(opts *bind.CallOpts, owner_ common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "allowance", owner_, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner_, address spender) view returns(uint256)
func (_MLS *MLSSession) Allowance(owner_ common.Address, spender common.Address) (*big.Int, error) {
	return _MLS.Contract.Allowance(&_MLS.CallOpts, owner_, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner_, address spender) view returns(uint256)
func (_MLS *MLSCallerSession) Allowance(owner_ common.Address, spender common.Address) (*big.Int, error) {
	return _MLS.Contract.Allowance(&_MLS.CallOpts, owner_, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address who) view returns(uint256)
func (_MLS *MLSCaller) BalanceOf(opts *bind.CallOpts, who common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "balanceOf", who)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address who) view returns(uint256)
func (_MLS *MLSSession) BalanceOf(who common.Address) (*big.Int, error) {
	return _MLS.Contract.BalanceOf(&_MLS.CallOpts, who)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address who) view returns(uint256)
func (_MLS *MLSCallerSession) BalanceOf(who common.Address) (*big.Int, error) {
	return _MLS.Contract.BalanceOf(&_MLS.CallOpts, who)
}

// BalanceOfUnderlying is a free data retrieval call binding the contract method 0x3af9e669.
//
// Solidity: function balanceOfUnderlying(address who) view returns(uint256)
func (_MLS *MLSCaller) BalanceOfUnderlying(opts *bind.CallOpts, who common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "balanceOfUnderlying", who)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOfUnderlying is a free data retrieval call binding the contract method 0x3af9e669.
//
// Solidity: function balanceOfUnderlying(address who) view returns(uint256)
func (_MLS *MLSSession) BalanceOfUnderlying(who common.Address) (*big.Int, error) {
	return _MLS.Contract.BalanceOfUnderlying(&_MLS.CallOpts, who)
}

// BalanceOfUnderlying is a free data retrieval call binding the contract method 0x3af9e669.
//
// Solidity: function balanceOfUnderlying(address who) view returns(uint256)
func (_MLS *MLSCallerSession) BalanceOfUnderlying(who common.Address) (*big.Int, error) {
	return _MLS.Contract.BalanceOfUnderlying(&_MLS.CallOpts, who)
}

// Burner is a free data retrieval call binding the contract method 0x27810b6e.
//
// Solidity: function burner() view returns(address)
func (_MLS *MLSCaller) Burner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "burner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Burner is a free data retrieval call binding the contract method 0x27810b6e.
//
// Solidity: function burner() view returns(address)
func (_MLS *MLSSession) Burner() (common.Address, error) {
	return _MLS.Contract.Burner(&_MLS.CallOpts)
}

// Burner is a free data retrieval call binding the contract method 0x27810b6e.
//
// Solidity: function burner() view returns(address)
func (_MLS *MLSCallerSession) Burner() (common.Address, error) {
	return _MLS.Contract.Burner(&_MLS.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MLS *MLSCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MLS *MLSSession) Decimals() (uint8, error) {
	return _MLS.Contract.Decimals(&_MLS.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MLS *MLSCallerSession) Decimals() (uint8, error) {
	return _MLS.Contract.Decimals(&_MLS.CallOpts)
}

// FragmentToYam is a free data retrieval call binding the contract method 0x09c86403.
//
// Solidity: function fragmentToYam(uint256 value) view returns(uint256)
func (_MLS *MLSCaller) FragmentToYam(opts *bind.CallOpts, value *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "fragmentToYam", value)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FragmentToYam is a free data retrieval call binding the contract method 0x09c86403.
//
// Solidity: function fragmentToYam(uint256 value) view returns(uint256)
func (_MLS *MLSSession) FragmentToYam(value *big.Int) (*big.Int, error) {
	return _MLS.Contract.FragmentToYam(&_MLS.CallOpts, value)
}

// FragmentToYam is a free data retrieval call binding the contract method 0x09c86403.
//
// Solidity: function fragmentToYam(uint256 value) view returns(uint256)
func (_MLS *MLSCallerSession) FragmentToYam(value *big.Int) (*big.Int, error) {
	return _MLS.Contract.FragmentToYam(&_MLS.CallOpts, value)
}

// Frozen is a free data retrieval call binding the contract method 0x054f7d9c.
//
// Solidity: function frozen() view returns(bool)
func (_MLS *MLSCaller) Frozen(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "frozen")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Frozen is a free data retrieval call binding the contract method 0x054f7d9c.
//
// Solidity: function frozen() view returns(bool)
func (_MLS *MLSSession) Frozen() (bool, error) {
	return _MLS.Contract.Frozen(&_MLS.CallOpts)
}

// Frozen is a free data retrieval call binding the contract method 0x054f7d9c.
//
// Solidity: function frozen() view returns(bool)
func (_MLS *MLSCallerSession) Frozen() (bool, error) {
	return _MLS.Contract.Frozen(&_MLS.CallOpts)
}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_MLS *MLSCaller) Gov(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "gov")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_MLS *MLSSession) Gov() (common.Address, error) {
	return _MLS.Contract.Gov(&_MLS.CallOpts)
}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_MLS *MLSCallerSession) Gov() (common.Address, error) {
	return _MLS.Contract.Gov(&_MLS.CallOpts)
}

// InitSupply is a free data retrieval call binding the contract method 0x97d63f93.
//
// Solidity: function initSupply() view returns(uint256)
func (_MLS *MLSCaller) InitSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "initSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// InitSupply is a free data retrieval call binding the contract method 0x97d63f93.
//
// Solidity: function initSupply() view returns(uint256)
func (_MLS *MLSSession) InitSupply() (*big.Int, error) {
	return _MLS.Contract.InitSupply(&_MLS.CallOpts)
}

// InitSupply is a free data retrieval call binding the contract method 0x97d63f93.
//
// Solidity: function initSupply() view returns(uint256)
func (_MLS *MLSCallerSession) InitSupply() (*big.Int, error) {
	return _MLS.Contract.InitSupply(&_MLS.CallOpts)
}

// InternalDecimals is a free data retrieval call binding the contract method 0x64dd48f5.
//
// Solidity: function internalDecimals() view returns(uint256)
func (_MLS *MLSCaller) InternalDecimals(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "internalDecimals")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// InternalDecimals is a free data retrieval call binding the contract method 0x64dd48f5.
//
// Solidity: function internalDecimals() view returns(uint256)
func (_MLS *MLSSession) InternalDecimals() (*big.Int, error) {
	return _MLS.Contract.InternalDecimals(&_MLS.CallOpts)
}

// InternalDecimals is a free data retrieval call binding the contract method 0x64dd48f5.
//
// Solidity: function internalDecimals() view returns(uint256)
func (_MLS *MLSCallerSession) InternalDecimals() (*big.Int, error) {
	return _MLS.Contract.InternalDecimals(&_MLS.CallOpts)
}

// MaxScalingFactor is a free data retrieval call binding the contract method 0x11d3e6c4.
//
// Solidity: function maxScalingFactor() view returns(uint256)
func (_MLS *MLSCaller) MaxScalingFactor(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "maxScalingFactor")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxScalingFactor is a free data retrieval call binding the contract method 0x11d3e6c4.
//
// Solidity: function maxScalingFactor() view returns(uint256)
func (_MLS *MLSSession) MaxScalingFactor() (*big.Int, error) {
	return _MLS.Contract.MaxScalingFactor(&_MLS.CallOpts)
}

// MaxScalingFactor is a free data retrieval call binding the contract method 0x11d3e6c4.
//
// Solidity: function maxScalingFactor() view returns(uint256)
func (_MLS *MLSCallerSession) MaxScalingFactor() (*big.Int, error) {
	return _MLS.Contract.MaxScalingFactor(&_MLS.CallOpts)
}

// Minter is a free data retrieval call binding the contract method 0x07546172.
//
// Solidity: function minter() view returns(address)
func (_MLS *MLSCaller) Minter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "minter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Minter is a free data retrieval call binding the contract method 0x07546172.
//
// Solidity: function minter() view returns(address)
func (_MLS *MLSSession) Minter() (common.Address, error) {
	return _MLS.Contract.Minter(&_MLS.CallOpts)
}

// Minter is a free data retrieval call binding the contract method 0x07546172.
//
// Solidity: function minter() view returns(address)
func (_MLS *MLSCallerSession) Minter() (common.Address, error) {
	return _MLS.Contract.Minter(&_MLS.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MLS *MLSCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MLS *MLSSession) Name() (string, error) {
	return _MLS.Contract.Name(&_MLS.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MLS *MLSCallerSession) Name() (string, error) {
	return _MLS.Contract.Name(&_MLS.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_MLS *MLSCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_MLS *MLSSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _MLS.Contract.Nonces(&_MLS.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_MLS *MLSCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _MLS.Contract.Nonces(&_MLS.CallOpts, arg0)
}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_MLS *MLSCaller) PendingGov(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "pendingGov")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_MLS *MLSSession) PendingGov() (common.Address, error) {
	return _MLS.Contract.PendingGov(&_MLS.CallOpts)
}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_MLS *MLSCallerSession) PendingGov() (common.Address, error) {
	return _MLS.Contract.PendingGov(&_MLS.CallOpts)
}

// Rebaser is a free data retrieval call binding the contract method 0x11fd8a83.
//
// Solidity: function rebaser() view returns(address)
func (_MLS *MLSCaller) Rebaser(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "rebaser")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Rebaser is a free data retrieval call binding the contract method 0x11fd8a83.
//
// Solidity: function rebaser() view returns(address)
func (_MLS *MLSSession) Rebaser() (common.Address, error) {
	return _MLS.Contract.Rebaser(&_MLS.CallOpts)
}

// Rebaser is a free data retrieval call binding the contract method 0x11fd8a83.
//
// Solidity: function rebaser() view returns(address)
func (_MLS *MLSCallerSession) Rebaser() (common.Address, error) {
	return _MLS.Contract.Rebaser(&_MLS.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MLS *MLSCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MLS *MLSSession) Symbol() (string, error) {
	return _MLS.Contract.Symbol(&_MLS.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MLS *MLSCallerSession) Symbol() (string, error) {
	return _MLS.Contract.Symbol(&_MLS.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MLS *MLSCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MLS *MLSSession) TotalSupply() (*big.Int, error) {
	return _MLS.Contract.TotalSupply(&_MLS.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MLS *MLSCallerSession) TotalSupply() (*big.Int, error) {
	return _MLS.Contract.TotalSupply(&_MLS.CallOpts)
}

// YamToFragment is a free data retrieval call binding the contract method 0xf18d9b63.
//
// Solidity: function yamToFragment(uint256 yam) view returns(uint256)
func (_MLS *MLSCaller) YamToFragment(opts *bind.CallOpts, yam *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "yamToFragment", yam)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// YamToFragment is a free data retrieval call binding the contract method 0xf18d9b63.
//
// Solidity: function yamToFragment(uint256 yam) view returns(uint256)
func (_MLS *MLSSession) YamToFragment(yam *big.Int) (*big.Int, error) {
	return _MLS.Contract.YamToFragment(&_MLS.CallOpts, yam)
}

// YamToFragment is a free data retrieval call binding the contract method 0xf18d9b63.
//
// Solidity: function yamToFragment(uint256 yam) view returns(uint256)
func (_MLS *MLSCallerSession) YamToFragment(yam *big.Int) (*big.Int, error) {
	return _MLS.Contract.YamToFragment(&_MLS.CallOpts, yam)
}

// YamsScalingFactor is a free data retrieval call binding the contract method 0xb6fa8576.
//
// Solidity: function yamsScalingFactor() view returns(uint256)
func (_MLS *MLSCaller) YamsScalingFactor(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "yamsScalingFactor")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// YamsScalingFactor is a free data retrieval call binding the contract method 0xb6fa8576.
//
// Solidity: function yamsScalingFactor() view returns(uint256)
func (_MLS *MLSSession) YamsScalingFactor() (*big.Int, error) {
	return _MLS.Contract.YamsScalingFactor(&_MLS.CallOpts)
}

// YamsScalingFactor is a free data retrieval call binding the contract method 0xb6fa8576.
//
// Solidity: function yamsScalingFactor() view returns(uint256)
func (_MLS *MLSCallerSession) YamsScalingFactor() (*big.Int, error) {
	return _MLS.Contract.YamsScalingFactor(&_MLS.CallOpts)
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_MLS *MLSTransactor) AcceptGov(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "_acceptGov")
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_MLS *MLSSession) AcceptGov() (*types.Transaction, error) {
	return _MLS.Contract.AcceptGov(&_MLS.TransactOpts)
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_MLS *MLSTransactorSession) AcceptGov() (*types.Transaction, error) {
	return _MLS.Contract.AcceptGov(&_MLS.TransactOpts)
}

// SetBurner is a paid mutator transaction binding the contract method 0x34c176b0.
//
// Solidity: function _setBurner(address burner_) returns()
func (_MLS *MLSTransactor) SetBurner(opts *bind.TransactOpts, burner_ common.Address) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "_setBurner", burner_)
}

// SetBurner is a paid mutator transaction binding the contract method 0x34c176b0.
//
// Solidity: function _setBurner(address burner_) returns()
func (_MLS *MLSSession) SetBurner(burner_ common.Address) (*types.Transaction, error) {
	return _MLS.Contract.SetBurner(&_MLS.TransactOpts, burner_)
}

// SetBurner is a paid mutator transaction binding the contract method 0x34c176b0.
//
// Solidity: function _setBurner(address burner_) returns()
func (_MLS *MLSTransactorSession) SetBurner(burner_ common.Address) (*types.Transaction, error) {
	return _MLS.Contract.SetBurner(&_MLS.TransactOpts, burner_)
}

// SetMinter is a paid mutator transaction binding the contract method 0x2373f091.
//
// Solidity: function _setMinter(address minter_) returns()
func (_MLS *MLSTransactor) SetMinter(opts *bind.TransactOpts, minter_ common.Address) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "_setMinter", minter_)
}

// SetMinter is a paid mutator transaction binding the contract method 0x2373f091.
//
// Solidity: function _setMinter(address minter_) returns()
func (_MLS *MLSSession) SetMinter(minter_ common.Address) (*types.Transaction, error) {
	return _MLS.Contract.SetMinter(&_MLS.TransactOpts, minter_)
}

// SetMinter is a paid mutator transaction binding the contract method 0x2373f091.
//
// Solidity: function _setMinter(address minter_) returns()
func (_MLS *MLSTransactorSession) SetMinter(minter_ common.Address) (*types.Transaction, error) {
	return _MLS.Contract.SetMinter(&_MLS.TransactOpts, minter_)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_MLS *MLSTransactor) SetPendingGov(opts *bind.TransactOpts, pendingGov_ common.Address) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "_setPendingGov", pendingGov_)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_MLS *MLSSession) SetPendingGov(pendingGov_ common.Address) (*types.Transaction, error) {
	return _MLS.Contract.SetPendingGov(&_MLS.TransactOpts, pendingGov_)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_MLS *MLSTransactorSession) SetPendingGov(pendingGov_ common.Address) (*types.Transaction, error) {
	return _MLS.Contract.SetPendingGov(&_MLS.TransactOpts, pendingGov_)
}

// SetRebaser is a paid mutator transaction binding the contract method 0xfa8f3455.
//
// Solidity: function _setRebaser(address rebaser_) returns()
func (_MLS *MLSTransactor) SetRebaser(opts *bind.TransactOpts, rebaser_ common.Address) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "_setRebaser", rebaser_)
}

// SetRebaser is a paid mutator transaction binding the contract method 0xfa8f3455.
//
// Solidity: function _setRebaser(address rebaser_) returns()
func (_MLS *MLSSession) SetRebaser(rebaser_ common.Address) (*types.Transaction, error) {
	return _MLS.Contract.SetRebaser(&_MLS.TransactOpts, rebaser_)
}

// SetRebaser is a paid mutator transaction binding the contract method 0xfa8f3455.
//
// Solidity: function _setRebaser(address rebaser_) returns()
func (_MLS *MLSTransactorSession) SetRebaser(rebaser_ common.Address) (*types.Transaction, error) {
	return _MLS.Contract.SetRebaser(&_MLS.TransactOpts, rebaser_)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_MLS *MLSTransactor) Approve(opts *bind.TransactOpts, spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "approve", spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_MLS *MLSSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.Approve(&_MLS.TransactOpts, spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_MLS *MLSTransactorSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.Approve(&_MLS.TransactOpts, spender, value)
}

// Burn is a paid mutator transaction binding the contract method 0xfcd3533c.
//
// Solidity: function burn(uint256 value, address refundee) returns(bool)
func (_MLS *MLSTransactor) Burn(opts *bind.TransactOpts, value *big.Int, refundee common.Address) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "burn", value, refundee)
}

// Burn is a paid mutator transaction binding the contract method 0xfcd3533c.
//
// Solidity: function burn(uint256 value, address refundee) returns(bool)
func (_MLS *MLSSession) Burn(value *big.Int, refundee common.Address) (*types.Transaction, error) {
	return _MLS.Contract.Burn(&_MLS.TransactOpts, value, refundee)
}

// Burn is a paid mutator transaction binding the contract method 0xfcd3533c.
//
// Solidity: function burn(uint256 value, address refundee) returns(bool)
func (_MLS *MLSTransactorSession) Burn(value *big.Int, refundee common.Address) (*types.Transaction, error) {
	return _MLS.Contract.Burn(&_MLS.TransactOpts, value, refundee)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_MLS *MLSTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_MLS *MLSSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.DecreaseAllowance(&_MLS.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_MLS *MLSTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.DecreaseAllowance(&_MLS.TransactOpts, spender, subtractedValue)
}

// Freeze is a paid mutator transaction binding the contract method 0xb5bf15e5.
//
// Solidity: function freeze(bool status) returns(bool)
func (_MLS *MLSTransactor) Freeze(opts *bind.TransactOpts, status bool) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "freeze", status)
}

// Freeze is a paid mutator transaction binding the contract method 0xb5bf15e5.
//
// Solidity: function freeze(bool status) returns(bool)
func (_MLS *MLSSession) Freeze(status bool) (*types.Transaction, error) {
	return _MLS.Contract.Freeze(&_MLS.TransactOpts, status)
}

// Freeze is a paid mutator transaction binding the contract method 0xb5bf15e5.
//
// Solidity: function freeze(bool status) returns(bool)
func (_MLS *MLSTransactorSession) Freeze(status bool) (*types.Transaction, error) {
	return _MLS.Contract.Freeze(&_MLS.TransactOpts, status)
}

// GovTransferFrom is a paid mutator transaction binding the contract method 0xdee27b23.
//
// Solidity: function govTransferFrom(address from, address to, uint256 value) returns(bool)
func (_MLS *MLSTransactor) GovTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "govTransferFrom", from, to, value)
}

// GovTransferFrom is a paid mutator transaction binding the contract method 0xdee27b23.
//
// Solidity: function govTransferFrom(address from, address to, uint256 value) returns(bool)
func (_MLS *MLSSession) GovTransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.GovTransferFrom(&_MLS.TransactOpts, from, to, value)
}

// GovTransferFrom is a paid mutator transaction binding the contract method 0xdee27b23.
//
// Solidity: function govTransferFrom(address from, address to, uint256 value) returns(bool)
func (_MLS *MLSTransactorSession) GovTransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.GovTransferFrom(&_MLS.TransactOpts, from, to, value)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_MLS *MLSTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_MLS *MLSSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.IncreaseAllowance(&_MLS.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_MLS *MLSTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.IncreaseAllowance(&_MLS.TransactOpts, spender, addedValue)
}

// Initialize is a paid mutator transaction binding the contract method 0x1624f6c6.
//
// Solidity: function initialize(string name_, string symbol_, uint8 decimals_) returns()
func (_MLS *MLSTransactor) Initialize(opts *bind.TransactOpts, name_ string, symbol_ string, decimals_ uint8) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "initialize", name_, symbol_, decimals_)
}

// Initialize is a paid mutator transaction binding the contract method 0x1624f6c6.
//
// Solidity: function initialize(string name_, string symbol_, uint8 decimals_) returns()
func (_MLS *MLSSession) Initialize(name_ string, symbol_ string, decimals_ uint8) (*types.Transaction, error) {
	return _MLS.Contract.Initialize(&_MLS.TransactOpts, name_, symbol_, decimals_)
}

// Initialize is a paid mutator transaction binding the contract method 0x1624f6c6.
//
// Solidity: function initialize(string name_, string symbol_, uint8 decimals_) returns()
func (_MLS *MLSTransactorSession) Initialize(name_ string, symbol_ string, decimals_ uint8) (*types.Transaction, error) {
	return _MLS.Contract.Initialize(&_MLS.TransactOpts, name_, symbol_, decimals_)
}

// Initialize0 is a paid mutator transaction binding the contract method 0x6c945221.
//
// Solidity: function initialize(string name_, string symbol_, uint8 decimals_, address initial_owner, uint256 initTotalSupply_) returns()
func (_MLS *MLSTransactor) Initialize0(opts *bind.TransactOpts, name_ string, symbol_ string, decimals_ uint8, initial_owner common.Address, initTotalSupply_ *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "initialize0", name_, symbol_, decimals_, initial_owner, initTotalSupply_)
}

// Initialize0 is a paid mutator transaction binding the contract method 0x6c945221.
//
// Solidity: function initialize(string name_, string symbol_, uint8 decimals_, address initial_owner, uint256 initTotalSupply_) returns()
func (_MLS *MLSSession) Initialize0(name_ string, symbol_ string, decimals_ uint8, initial_owner common.Address, initTotalSupply_ *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.Initialize0(&_MLS.TransactOpts, name_, symbol_, decimals_, initial_owner, initTotalSupply_)
}

// Initialize0 is a paid mutator transaction binding the contract method 0x6c945221.
//
// Solidity: function initialize(string name_, string symbol_, uint8 decimals_, address initial_owner, uint256 initTotalSupply_) returns()
func (_MLS *MLSTransactorSession) Initialize0(name_ string, symbol_ string, decimals_ uint8, initial_owner common.Address, initTotalSupply_ *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.Initialize0(&_MLS.TransactOpts, name_, symbol_, decimals_, initial_owner, initTotalSupply_)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address to, uint256 amount) returns(bool)
func (_MLS *MLSTransactor) Mint(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "mint", to, amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address to, uint256 amount) returns(bool)
func (_MLS *MLSSession) Mint(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.Mint(&_MLS.TransactOpts, to, amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address to, uint256 amount) returns(bool)
func (_MLS *MLSTransactorSession) Mint(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.Mint(&_MLS.TransactOpts, to, amount)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_MLS *MLSTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_MLS *MLSSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _MLS.Contract.Permit(&_MLS.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_MLS *MLSTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _MLS.Contract.Permit(&_MLS.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Rebase is a paid mutator transaction binding the contract method 0x7af548c1.
//
// Solidity: function rebase(uint256 epoch, uint256 indexDelta, bool positive) returns(uint256)
func (_MLS *MLSTransactor) Rebase(opts *bind.TransactOpts, epoch *big.Int, indexDelta *big.Int, positive bool) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "rebase", epoch, indexDelta, positive)
}

// Rebase is a paid mutator transaction binding the contract method 0x7af548c1.
//
// Solidity: function rebase(uint256 epoch, uint256 indexDelta, bool positive) returns(uint256)
func (_MLS *MLSSession) Rebase(epoch *big.Int, indexDelta *big.Int, positive bool) (*types.Transaction, error) {
	return _MLS.Contract.Rebase(&_MLS.TransactOpts, epoch, indexDelta, positive)
}

// Rebase is a paid mutator transaction binding the contract method 0x7af548c1.
//
// Solidity: function rebase(uint256 epoch, uint256 indexDelta, bool positive) returns(uint256)
func (_MLS *MLSTransactorSession) Rebase(epoch *big.Int, indexDelta *big.Int, positive bool) (*types.Transaction, error) {
	return _MLS.Contract.Rebase(&_MLS.TransactOpts, epoch, indexDelta, positive)
}

// RescueTokens is a paid mutator transaction binding the contract method 0xcea9d26f.
//
// Solidity: function rescueTokens(address token, address to, uint256 amount) returns(bool)
func (_MLS *MLSTransactor) RescueTokens(opts *bind.TransactOpts, token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "rescueTokens", token, to, amount)
}

// RescueTokens is a paid mutator transaction binding the contract method 0xcea9d26f.
//
// Solidity: function rescueTokens(address token, address to, uint256 amount) returns(bool)
func (_MLS *MLSSession) RescueTokens(token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.RescueTokens(&_MLS.TransactOpts, token, to, amount)
}

// RescueTokens is a paid mutator transaction binding the contract method 0xcea9d26f.
//
// Solidity: function rescueTokens(address token, address to, uint256 amount) returns(bool)
func (_MLS *MLSTransactorSession) RescueTokens(token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.RescueTokens(&_MLS.TransactOpts, token, to, amount)
}

// SetRebase is a paid mutator transaction binding the contract method 0xaacffefb.
//
// Solidity: function setRebase(uint256 epoch, uint256 value) returns(uint256)
func (_MLS *MLSTransactor) SetRebase(opts *bind.TransactOpts, epoch *big.Int, value *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "setRebase", epoch, value)
}

// SetRebase is a paid mutator transaction binding the contract method 0xaacffefb.
//
// Solidity: function setRebase(uint256 epoch, uint256 value) returns(uint256)
func (_MLS *MLSSession) SetRebase(epoch *big.Int, value *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.SetRebase(&_MLS.TransactOpts, epoch, value)
}

// SetRebase is a paid mutator transaction binding the contract method 0xaacffefb.
//
// Solidity: function setRebase(uint256 epoch, uint256 value) returns(uint256)
func (_MLS *MLSTransactorSession) SetRebase(epoch *big.Int, value *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.SetRebase(&_MLS.TransactOpts, epoch, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_MLS *MLSTransactor) Transfer(opts *bind.TransactOpts, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "transfer", to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_MLS *MLSSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.Transfer(&_MLS.TransactOpts, to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_MLS *MLSTransactorSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.Transfer(&_MLS.TransactOpts, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_MLS *MLSTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "transferFrom", from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_MLS *MLSSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.TransferFrom(&_MLS.TransactOpts, from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_MLS *MLSTransactorSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.TransferFrom(&_MLS.TransactOpts, from, to, value)
}

// MLSApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the MLS contract.
type MLSApprovalIterator struct {
	Event *MLSApproval // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MLSApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSApproval)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MLSApproval)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MLSApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSApproval represents a Approval event raised by the MLS contract.
type MLSApproval struct {
	Owner   common.Address
	Spender common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_MLS *MLSFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*MLSApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _MLS.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &MLSApprovalIterator{contract: _MLS.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_MLS *MLSFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *MLSApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _MLS.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSApproval)
				if err := _MLS.contract.UnpackLog(event, "Approval", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_MLS *MLSFilterer) ParseApproval(log types.Log) (*MLSApproval, error) {
	event := new(MLSApproval)
	if err := _MLS.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the MLS contract.
type MLSBurnIterator struct {
	Event *MLSBurn // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MLSBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSBurn)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MLSBurn)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MLSBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSBurn represents a Burn event raised by the MLS contract.
type MLSBurn struct {
	From     common.Address
	Amount   *big.Int
	Refundee common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0xdbdf9b8e4b75e75b162d151ec8fc7f0561cabab5fcccfa2600be62223e4300c4.
//
// Solidity: event Burn(address from, uint256 amount, address refundee)
func (_MLS *MLSFilterer) FilterBurn(opts *bind.FilterOpts) (*MLSBurnIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "Burn")
	if err != nil {
		return nil, err
	}
	return &MLSBurnIterator{contract: _MLS.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0xdbdf9b8e4b75e75b162d151ec8fc7f0561cabab5fcccfa2600be62223e4300c4.
//
// Solidity: event Burn(address from, uint256 amount, address refundee)
func (_MLS *MLSFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *MLSBurn) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "Burn")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSBurn)
				if err := _MLS.contract.UnpackLog(event, "Burn", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBurn is a log parse operation binding the contract event 0xdbdf9b8e4b75e75b162d151ec8fc7f0561cabab5fcccfa2600be62223e4300c4.
//
// Solidity: event Burn(address from, uint256 amount, address refundee)
func (_MLS *MLSFilterer) ParseBurn(log types.Log) (*MLSBurn, error) {
	event := new(MLSBurn)
	if err := _MLS.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the MLS contract.
type MLSMintIterator struct {
	Event *MLSMint // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MLSMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSMint)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MLSMint)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MLSMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSMint represents a Mint event raised by the MLS contract.
type MLSMint struct {
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address to, uint256 amount)
func (_MLS *MLSFilterer) FilterMint(opts *bind.FilterOpts) (*MLSMintIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "Mint")
	if err != nil {
		return nil, err
	}
	return &MLSMintIterator{contract: _MLS.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address to, uint256 amount)
func (_MLS *MLSFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *MLSMint) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "Mint")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSMint)
				if err := _MLS.contract.UnpackLog(event, "Mint", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMint is a log parse operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address to, uint256 amount)
func (_MLS *MLSFilterer) ParseMint(log types.Log) (*MLSMint, error) {
	event := new(MLSMint)
	if err := _MLS.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSNewBurnerIterator is returned from FilterNewBurner and is used to iterate over the raw logs and unpacked data for NewBurner events raised by the MLS contract.
type MLSNewBurnerIterator struct {
	Event *MLSNewBurner // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MLSNewBurnerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSNewBurner)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MLSNewBurner)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MLSNewBurnerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSNewBurnerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSNewBurner represents a NewBurner event raised by the MLS contract.
type MLSNewBurner struct {
	OldBurner common.Address
	NewBurner common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterNewBurner is a free log retrieval operation binding the contract event 0xac2c06b3d791902c7614efa70f7dd28e256a2c15bb89b24bfaab6d52423483a8.
//
// Solidity: event NewBurner(address oldBurner, address newBurner)
func (_MLS *MLSFilterer) FilterNewBurner(opts *bind.FilterOpts) (*MLSNewBurnerIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "NewBurner")
	if err != nil {
		return nil, err
	}
	return &MLSNewBurnerIterator{contract: _MLS.contract, event: "NewBurner", logs: logs, sub: sub}, nil
}

// WatchNewBurner is a free log subscription operation binding the contract event 0xac2c06b3d791902c7614efa70f7dd28e256a2c15bb89b24bfaab6d52423483a8.
//
// Solidity: event NewBurner(address oldBurner, address newBurner)
func (_MLS *MLSFilterer) WatchNewBurner(opts *bind.WatchOpts, sink chan<- *MLSNewBurner) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "NewBurner")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSNewBurner)
				if err := _MLS.contract.UnpackLog(event, "NewBurner", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNewBurner is a log parse operation binding the contract event 0xac2c06b3d791902c7614efa70f7dd28e256a2c15bb89b24bfaab6d52423483a8.
//
// Solidity: event NewBurner(address oldBurner, address newBurner)
func (_MLS *MLSFilterer) ParseNewBurner(log types.Log) (*MLSNewBurner, error) {
	event := new(MLSNewBurner)
	if err := _MLS.contract.UnpackLog(event, "NewBurner", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSNewGovIterator is returned from FilterNewGov and is used to iterate over the raw logs and unpacked data for NewGov events raised by the MLS contract.
type MLSNewGovIterator struct {
	Event *MLSNewGov // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MLSNewGovIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSNewGov)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MLSNewGov)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MLSNewGovIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSNewGovIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSNewGov represents a NewGov event raised by the MLS contract.
type MLSNewGov struct {
	OldGov common.Address
	NewGov common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterNewGov is a free log retrieval operation binding the contract event 0x1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d5523.
//
// Solidity: event NewGov(address oldGov, address newGov)
func (_MLS *MLSFilterer) FilterNewGov(opts *bind.FilterOpts) (*MLSNewGovIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "NewGov")
	if err != nil {
		return nil, err
	}
	return &MLSNewGovIterator{contract: _MLS.contract, event: "NewGov", logs: logs, sub: sub}, nil
}

// WatchNewGov is a free log subscription operation binding the contract event 0x1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d5523.
//
// Solidity: event NewGov(address oldGov, address newGov)
func (_MLS *MLSFilterer) WatchNewGov(opts *bind.WatchOpts, sink chan<- *MLSNewGov) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "NewGov")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSNewGov)
				if err := _MLS.contract.UnpackLog(event, "NewGov", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNewGov is a log parse operation binding the contract event 0x1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d5523.
//
// Solidity: event NewGov(address oldGov, address newGov)
func (_MLS *MLSFilterer) ParseNewGov(log types.Log) (*MLSNewGov, error) {
	event := new(MLSNewGov)
	if err := _MLS.contract.UnpackLog(event, "NewGov", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSNewMinterIterator is returned from FilterNewMinter and is used to iterate over the raw logs and unpacked data for NewMinter events raised by the MLS contract.
type MLSNewMinterIterator struct {
	Event *MLSNewMinter // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MLSNewMinterIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSNewMinter)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MLSNewMinter)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MLSNewMinterIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSNewMinterIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSNewMinter represents a NewMinter event raised by the MLS contract.
type MLSNewMinter struct {
	OldMinter common.Address
	NewMinter common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterNewMinter is a free log retrieval operation binding the contract event 0x0b5e7be615a67a819aff3f47c967d1535cead1b98db60fafdcbf22dcaa8fa5a9.
//
// Solidity: event NewMinter(address oldMinter, address newMinter)
func (_MLS *MLSFilterer) FilterNewMinter(opts *bind.FilterOpts) (*MLSNewMinterIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "NewMinter")
	if err != nil {
		return nil, err
	}
	return &MLSNewMinterIterator{contract: _MLS.contract, event: "NewMinter", logs: logs, sub: sub}, nil
}

// WatchNewMinter is a free log subscription operation binding the contract event 0x0b5e7be615a67a819aff3f47c967d1535cead1b98db60fafdcbf22dcaa8fa5a9.
//
// Solidity: event NewMinter(address oldMinter, address newMinter)
func (_MLS *MLSFilterer) WatchNewMinter(opts *bind.WatchOpts, sink chan<- *MLSNewMinter) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "NewMinter")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSNewMinter)
				if err := _MLS.contract.UnpackLog(event, "NewMinter", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNewMinter is a log parse operation binding the contract event 0x0b5e7be615a67a819aff3f47c967d1535cead1b98db60fafdcbf22dcaa8fa5a9.
//
// Solidity: event NewMinter(address oldMinter, address newMinter)
func (_MLS *MLSFilterer) ParseNewMinter(log types.Log) (*MLSNewMinter, error) {
	event := new(MLSNewMinter)
	if err := _MLS.contract.UnpackLog(event, "NewMinter", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSNewPendingGovIterator is returned from FilterNewPendingGov and is used to iterate over the raw logs and unpacked data for NewPendingGov events raised by the MLS contract.
type MLSNewPendingGovIterator struct {
	Event *MLSNewPendingGov // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MLSNewPendingGovIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSNewPendingGov)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MLSNewPendingGov)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MLSNewPendingGovIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSNewPendingGovIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSNewPendingGov represents a NewPendingGov event raised by the MLS contract.
type MLSNewPendingGov struct {
	OldPendingGov common.Address
	NewPendingGov common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterNewPendingGov is a free log retrieval operation binding the contract event 0x6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e.
//
// Solidity: event NewPendingGov(address oldPendingGov, address newPendingGov)
func (_MLS *MLSFilterer) FilterNewPendingGov(opts *bind.FilterOpts) (*MLSNewPendingGovIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "NewPendingGov")
	if err != nil {
		return nil, err
	}
	return &MLSNewPendingGovIterator{contract: _MLS.contract, event: "NewPendingGov", logs: logs, sub: sub}, nil
}

// WatchNewPendingGov is a free log subscription operation binding the contract event 0x6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e.
//
// Solidity: event NewPendingGov(address oldPendingGov, address newPendingGov)
func (_MLS *MLSFilterer) WatchNewPendingGov(opts *bind.WatchOpts, sink chan<- *MLSNewPendingGov) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "NewPendingGov")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSNewPendingGov)
				if err := _MLS.contract.UnpackLog(event, "NewPendingGov", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNewPendingGov is a log parse operation binding the contract event 0x6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e.
//
// Solidity: event NewPendingGov(address oldPendingGov, address newPendingGov)
func (_MLS *MLSFilterer) ParseNewPendingGov(log types.Log) (*MLSNewPendingGov, error) {
	event := new(MLSNewPendingGov)
	if err := _MLS.contract.UnpackLog(event, "NewPendingGov", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSNewRebaserIterator is returned from FilterNewRebaser and is used to iterate over the raw logs and unpacked data for NewRebaser events raised by the MLS contract.
type MLSNewRebaserIterator struct {
	Event *MLSNewRebaser // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MLSNewRebaserIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSNewRebaser)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MLSNewRebaser)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MLSNewRebaserIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSNewRebaserIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSNewRebaser represents a NewRebaser event raised by the MLS contract.
type MLSNewRebaser struct {
	OldRebaser common.Address
	NewRebaser common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterNewRebaser is a free log retrieval operation binding the contract event 0x51f448520e2183de499e224808a409ee01a1f380edb2e8497572320c15030545.
//
// Solidity: event NewRebaser(address oldRebaser, address newRebaser)
func (_MLS *MLSFilterer) FilterNewRebaser(opts *bind.FilterOpts) (*MLSNewRebaserIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "NewRebaser")
	if err != nil {
		return nil, err
	}
	return &MLSNewRebaserIterator{contract: _MLS.contract, event: "NewRebaser", logs: logs, sub: sub}, nil
}

// WatchNewRebaser is a free log subscription operation binding the contract event 0x51f448520e2183de499e224808a409ee01a1f380edb2e8497572320c15030545.
//
// Solidity: event NewRebaser(address oldRebaser, address newRebaser)
func (_MLS *MLSFilterer) WatchNewRebaser(opts *bind.WatchOpts, sink chan<- *MLSNewRebaser) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "NewRebaser")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSNewRebaser)
				if err := _MLS.contract.UnpackLog(event, "NewRebaser", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNewRebaser is a log parse operation binding the contract event 0x51f448520e2183de499e224808a409ee01a1f380edb2e8497572320c15030545.
//
// Solidity: event NewRebaser(address oldRebaser, address newRebaser)
func (_MLS *MLSFilterer) ParseNewRebaser(log types.Log) (*MLSNewRebaser, error) {
	event := new(MLSNewRebaser)
	if err := _MLS.contract.UnpackLog(event, "NewRebaser", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSRebaseIterator is returned from FilterRebase and is used to iterate over the raw logs and unpacked data for Rebase events raised by the MLS contract.
type MLSRebaseIterator struct {
	Event *MLSRebase // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MLSRebaseIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSRebase)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MLSRebase)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MLSRebaseIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSRebaseIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSRebase represents a Rebase event raised by the MLS contract.
type MLSRebase struct {
	Epoch                 *big.Int
	PrevYamsScalingFactor *big.Int
	NewYamsScalingFactor  *big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterRebase is a free log retrieval operation binding the contract event 0xc6642d24d84e7f3d36ca39f5cce10e75639d9b158d5193aa350e2f900653e4c0.
//
// Solidity: event Rebase(uint256 epoch, uint256 prevYamsScalingFactor, uint256 newYamsScalingFactor)
func (_MLS *MLSFilterer) FilterRebase(opts *bind.FilterOpts) (*MLSRebaseIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "Rebase")
	if err != nil {
		return nil, err
	}
	return &MLSRebaseIterator{contract: _MLS.contract, event: "Rebase", logs: logs, sub: sub}, nil
}

// WatchRebase is a free log subscription operation binding the contract event 0xc6642d24d84e7f3d36ca39f5cce10e75639d9b158d5193aa350e2f900653e4c0.
//
// Solidity: event Rebase(uint256 epoch, uint256 prevYamsScalingFactor, uint256 newYamsScalingFactor)
func (_MLS *MLSFilterer) WatchRebase(opts *bind.WatchOpts, sink chan<- *MLSRebase) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "Rebase")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSRebase)
				if err := _MLS.contract.UnpackLog(event, "Rebase", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRebase is a log parse operation binding the contract event 0xc6642d24d84e7f3d36ca39f5cce10e75639d9b158d5193aa350e2f900653e4c0.
//
// Solidity: event Rebase(uint256 epoch, uint256 prevYamsScalingFactor, uint256 newYamsScalingFactor)
func (_MLS *MLSFilterer) ParseRebase(log types.Log) (*MLSRebase, error) {
	event := new(MLSRebase)
	if err := _MLS.contract.UnpackLog(event, "Rebase", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the MLS contract.
type MLSTransferIterator struct {
	Event *MLSTransfer // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MLSTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSTransfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MLSTransfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MLSTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSTransfer represents a Transfer event raised by the MLS contract.
type MLSTransfer struct {
	From   common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_MLS *MLSFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*MLSTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MLS.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &MLSTransferIterator{contract: _MLS.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_MLS *MLSFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *MLSTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MLS.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSTransfer)
				if err := _MLS.contract.UnpackLog(event, "Transfer", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_MLS *MLSFilterer) ParseTransfer(log types.Log) (*MLSTransfer, error) {
	event := new(MLSTransfer)
	if err := _MLS.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
