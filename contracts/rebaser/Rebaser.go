// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package Rebaser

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

// RebaserMetaData contains all meta data concerning the Rebaser contract.
var RebaserMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"stflip_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"rebaser_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"gov_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldGov\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newGov\",\"type\":\"address\"}],\"name\":\"NewGov\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldPendingGov\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newPendingGov\",\"type\":\"address\"}],\"name\":\"NewPendingGov\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldRebaser\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newRebaser\",\"type\":\"address\"}],\"name\":\"NewRebaser\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"SetRebase\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"_acceptGov\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newMaximumRebaseChange\",\"type\":\"uint256\"}],\"name\":\"_setMaximumRebaseChange\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newMinimumRebaseDelay\",\"type\":\"uint256\"}],\"name\":\"_setMinimumRebaseDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pendingGov_\",\"type\":\"address\"}],\"name\":\"_setPendingGov\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"rebaser_\",\"type\":\"address\"}],\"name\":\"_setRebaser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gov\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastRebase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastRebaseHeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"maximumRebaseChange\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minimumRebaseDelay\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingGov\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rebaser\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"epoch\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"setRebase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stflip\",\"outputs\":[{\"internalType\":\"contractstFlip\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60806040523480156200001157600080fd5b50604051620011e6380380620011e68339818101604052810190620000379190620001e2565b600060058190555082600760006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663b6fa85766040518163ffffffff1660e01b815260040160206040518083038186803b158015620000e957600080fd5b505afa158015620000fe573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906200012491906200023e565b60068190555081600260006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550806000806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550505050620002e7565b600081519050620001c581620002b3565b92915050565b600081519050620001dc81620002cd565b92915050565b600080600060608486031215620001fe57620001fd620002ae565b5b60006200020e86828701620001b4565b93505060206200022186828701620001b4565b92505060406200023486828701620001b4565b9150509250925092565b600060208284031215620002575762000256620002ae565b5b60006200026784828501620001cb565b91505092915050565b60006200027d8262000284565b9050919050565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b6000819050919050565b600080fd5b620002be8162000270565b8114620002ca57600080fd5b50565b620002d881620002a4565b8114620002e457600080fd5b50565b610eef80620002f76000396000f3fe608060405234801561001057600080fd5b50600436106100ea5760003560e01c806373f03dff1161008c578063dfcaf54c11610066578063dfcaf54c14610213578063f025b20914610231578063fa8f34551461024f578063fc0b46531461026b576100ea565b806373f03dff146101a957806378f353a1146101c5578063aacffefb146101e3576100ea565b80632e3e363b116100c85780632e3e363b146101495780632f62f8831461016557806345a7c98b146101815780634bda2e201461019f576100ea565b806311fd8a83146100ef57806312d43a511461010d578063252408101461012b575b600080fd5b6100f7610289565b6040516101049190610b6f565b60405180910390f35b6101156102af565b6040516101229190610b6f565b60405180910390f35b6101336102d3565b6040516101409190610b6f565b60405180910390f35b610163600480360381019061015e9190610a3f565b6102f9565b005b61017f600480360381019061017a9190610a3f565b61035b565b005b6101896103bd565b6040516101969190610c2e565b60405180910390f35b6101a76103c3565b005b6101c360048036038101906101be9190610a12565b610579565b005b6101cd610676565b6040516101da9190610c2e565b60405180910390f35b6101fd60048036038101906101f89190610a99565b61067c565b60405161020a9190610c2e565b60405180910390f35b61021b6108a4565b6040516102289190610c2e565b60405180910390f35b6102396108aa565b6040516102469190610bb3565b60405180910390f35b61026960048036038101906102649190610a12565b6108d0565b005b6102736109ab565b6040516102809190610c2e565b60405180910390f35b600260009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461035157600080fd5b8060048190555050565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146103b357600080fd5b8060038190555050565b60045481565b600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610453576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161044a90610bee565b60405180910390fd5b60008060009054906101000a900473ffffffffffffffffffffffffffffffffffffffff169050600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff166000806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055506000600160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d55238160008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1660405161056e929190610b8a565b60405180910390a150565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146105d157600080fd5b6000600160009054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905081600160006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e818360405161066a929190610b8a565b60405180910390a15050565b60065481565b6000600260009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161480610725575060008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16145b61072e57600080fd5b600354610754600654600654856107459190610cb4565b61074f9190610c83565b6109b1565b1115610795576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161078c90610bce565b60405180910390fd5b600454600554436107a69190610cb4565b10156107e7576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016107de90610c0e565b60405180910390fd5b6000600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1663aacffefb85856040518363ffffffff1660e01b8152600401610846929190610c49565b602060405180830381600087803b15801561086057600080fd5b505af1158015610874573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906108989190610a6c565b90508091505092915050565b60055481565b600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461092857600080fd5b600081905081600260006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f51f448520e2183de499e224808a409ee01a1f380edb2e8497572320c15030545818360405161099f929190610b8a565b60405180910390a15050565b60035481565b6000808212156109ca57816109c590610d64565b6109cc565b815b9050919050565b6000813590506109e281610e8b565b92915050565b6000813590506109f781610ea2565b92915050565b600081519050610a0c81610ea2565b92915050565b600060208284031215610a2857610a27610e0b565b5b6000610a36848285016109d3565b91505092915050565b600060208284031215610a5557610a54610e0b565b5b6000610a63848285016109e8565b91505092915050565b600060208284031215610a8257610a81610e0b565b5b6000610a90848285016109fd565b91505092915050565b60008060408385031215610ab057610aaf610e0b565b5b6000610abe858286016109e8565b9250506020610acf858286016109e8565b9150509250929050565b610ae281610ce8565b82525050565b610af181610d2e565b82525050565b6000610b04601883610c72565b9150610b0f82610e10565b602082019050919050565b6000610b27600883610c72565b9150610b3282610e39565b602082019050919050565b6000610b4a601883610c72565b9150610b5582610e62565b602082019050919050565b610b6981610d24565b82525050565b6000602082019050610b846000830184610ad9565b92915050565b6000604082019050610b9f6000830185610ad9565b610bac6020830184610ad9565b9392505050565b6000602082019050610bc86000830184610ae8565b92915050565b60006020820190508181036000830152610be781610af7565b9050919050565b60006020820190508181036000830152610c0781610b1a565b9050919050565b60006020820190508181036000830152610c2781610b3d565b9050919050565b6000602082019050610c436000830184610b60565b92915050565b6000604082019050610c5e6000830185610b60565b610c6b6020830184610b60565b9392505050565b600082825260208201905092915050565b6000610c8e82610d24565b9150610c9983610d24565b925082610ca957610ca8610ddc565b5b828204905092915050565b6000610cbf82610d24565b9150610cca83610d24565b925082821015610cdd57610cdc610dad565b5b828203905092915050565b6000610cf382610d04565b9050919050565b6000819050919050565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b6000819050919050565b6000610d3982610d40565b9050919050565b6000610d4b82610d52565b9050919050565b6000610d5d82610d04565b9050919050565b6000610d6f82610cfa565b91507f8000000000000000000000000000000000000000000000000000000000000000821415610da257610da1610dad565b5b816000039050919050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601260045260246000fd5b600080fd5b7f6f766572206d6178696d756d5265626173654368616e67650000000000000000600082015250565b7f2170656e64696e67000000000000000000000000000000000000000000000000600082015250565b7f756e646572206d696e696d756d52656261736544656c61790000000000000000600082015250565b610e9481610ce8565b8114610e9f57600080fd5b50565b610eab81610d24565b8114610eb657600080fd5b5056fea26469706673582212207f75676c8ef5d092fbf34178800ddcfb1db5867f112e85ab7ee2963bc36f62fd64736f6c63430008070033",
}

// RebaserABI is the input ABI used to generate the binding from.
// Deprecated: Use RebaserMetaData.ABI instead.
var RebaserABI = RebaserMetaData.ABI

// RebaserBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use RebaserMetaData.Bin instead.
var RebaserBin = RebaserMetaData.Bin

// DeployRebaser deploys a new Ethereum contract, binding an instance of Rebaser to it.
func DeployRebaser(auth *bind.TransactOpts, backend bind.ContractBackend, stflip_ common.Address, rebaser_ common.Address, gov_ common.Address) (common.Address, *types.Transaction, *Rebaser, error) {
	parsed, err := RebaserMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(RebaserBin), backend, stflip_, rebaser_, gov_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Rebaser{RebaserCaller: RebaserCaller{contract: contract}, RebaserTransactor: RebaserTransactor{contract: contract}, RebaserFilterer: RebaserFilterer{contract: contract}}, nil
}

// Rebaser is an auto generated Go binding around an Ethereum contract.
type Rebaser struct {
	RebaserCaller     // Read-only binding to the contract
	RebaserTransactor // Write-only binding to the contract
	RebaserFilterer   // Log filterer for contract events
}

// RebaserCaller is an auto generated read-only Go binding around an Ethereum contract.
type RebaserCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RebaserTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RebaserTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RebaserFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RebaserFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RebaserSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RebaserSession struct {
	Contract     *Rebaser          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RebaserCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RebaserCallerSession struct {
	Contract *RebaserCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// RebaserTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RebaserTransactorSession struct {
	Contract     *RebaserTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// RebaserRaw is an auto generated low-level Go binding around an Ethereum contract.
type RebaserRaw struct {
	Contract *Rebaser // Generic contract binding to access the raw methods on
}

// RebaserCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RebaserCallerRaw struct {
	Contract *RebaserCaller // Generic read-only contract binding to access the raw methods on
}

// RebaserTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RebaserTransactorRaw struct {
	Contract *RebaserTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRebaser creates a new instance of Rebaser, bound to a specific deployed contract.
func NewRebaser(address common.Address, backend bind.ContractBackend) (*Rebaser, error) {
	contract, err := bindRebaser(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Rebaser{RebaserCaller: RebaserCaller{contract: contract}, RebaserTransactor: RebaserTransactor{contract: contract}, RebaserFilterer: RebaserFilterer{contract: contract}}, nil
}

// NewRebaserCaller creates a new read-only instance of Rebaser, bound to a specific deployed contract.
func NewRebaserCaller(address common.Address, caller bind.ContractCaller) (*RebaserCaller, error) {
	contract, err := bindRebaser(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RebaserCaller{contract: contract}, nil
}

// NewRebaserTransactor creates a new write-only instance of Rebaser, bound to a specific deployed contract.
func NewRebaserTransactor(address common.Address, transactor bind.ContractTransactor) (*RebaserTransactor, error) {
	contract, err := bindRebaser(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RebaserTransactor{contract: contract}, nil
}

// NewRebaserFilterer creates a new log filterer instance of Rebaser, bound to a specific deployed contract.
func NewRebaserFilterer(address common.Address, filterer bind.ContractFilterer) (*RebaserFilterer, error) {
	contract, err := bindRebaser(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RebaserFilterer{contract: contract}, nil
}

// bindRebaser binds a generic wrapper to an already deployed contract.
func bindRebaser(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RebaserMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Rebaser *RebaserRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Rebaser.Contract.RebaserCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Rebaser *RebaserRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Rebaser.Contract.RebaserTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Rebaser *RebaserRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Rebaser.Contract.RebaserTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Rebaser *RebaserCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Rebaser.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Rebaser *RebaserTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Rebaser.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Rebaser *RebaserTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Rebaser.Contract.contract.Transact(opts, method, params...)
}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_Rebaser *RebaserCaller) Gov(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "gov")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_Rebaser *RebaserSession) Gov() (common.Address, error) {
	return _Rebaser.Contract.Gov(&_Rebaser.CallOpts)
}

// Gov is a free data retrieval call binding the contract method 0x12d43a51.
//
// Solidity: function gov() view returns(address)
func (_Rebaser *RebaserCallerSession) Gov() (common.Address, error) {
	return _Rebaser.Contract.Gov(&_Rebaser.CallOpts)
}

// LastRebase is a free data retrieval call binding the contract method 0x78f353a1.
//
// Solidity: function lastRebase() view returns(uint256)
func (_Rebaser *RebaserCaller) LastRebase(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "lastRebase")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastRebase is a free data retrieval call binding the contract method 0x78f353a1.
//
// Solidity: function lastRebase() view returns(uint256)
func (_Rebaser *RebaserSession) LastRebase() (*big.Int, error) {
	return _Rebaser.Contract.LastRebase(&_Rebaser.CallOpts)
}

// LastRebase is a free data retrieval call binding the contract method 0x78f353a1.
//
// Solidity: function lastRebase() view returns(uint256)
func (_Rebaser *RebaserCallerSession) LastRebase() (*big.Int, error) {
	return _Rebaser.Contract.LastRebase(&_Rebaser.CallOpts)
}

// LastRebaseHeight is a free data retrieval call binding the contract method 0xdfcaf54c.
//
// Solidity: function lastRebaseHeight() view returns(uint256)
func (_Rebaser *RebaserCaller) LastRebaseHeight(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "lastRebaseHeight")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastRebaseHeight is a free data retrieval call binding the contract method 0xdfcaf54c.
//
// Solidity: function lastRebaseHeight() view returns(uint256)
func (_Rebaser *RebaserSession) LastRebaseHeight() (*big.Int, error) {
	return _Rebaser.Contract.LastRebaseHeight(&_Rebaser.CallOpts)
}

// LastRebaseHeight is a free data retrieval call binding the contract method 0xdfcaf54c.
//
// Solidity: function lastRebaseHeight() view returns(uint256)
func (_Rebaser *RebaserCallerSession) LastRebaseHeight() (*big.Int, error) {
	return _Rebaser.Contract.LastRebaseHeight(&_Rebaser.CallOpts)
}

// MaximumRebaseChange is a free data retrieval call binding the contract method 0xfc0b4653.
//
// Solidity: function maximumRebaseChange() view returns(uint256)
func (_Rebaser *RebaserCaller) MaximumRebaseChange(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "maximumRebaseChange")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaximumRebaseChange is a free data retrieval call binding the contract method 0xfc0b4653.
//
// Solidity: function maximumRebaseChange() view returns(uint256)
func (_Rebaser *RebaserSession) MaximumRebaseChange() (*big.Int, error) {
	return _Rebaser.Contract.MaximumRebaseChange(&_Rebaser.CallOpts)
}

// MaximumRebaseChange is a free data retrieval call binding the contract method 0xfc0b4653.
//
// Solidity: function maximumRebaseChange() view returns(uint256)
func (_Rebaser *RebaserCallerSession) MaximumRebaseChange() (*big.Int, error) {
	return _Rebaser.Contract.MaximumRebaseChange(&_Rebaser.CallOpts)
}

// MinimumRebaseDelay is a free data retrieval call binding the contract method 0x45a7c98b.
//
// Solidity: function minimumRebaseDelay() view returns(uint256)
func (_Rebaser *RebaserCaller) MinimumRebaseDelay(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "minimumRebaseDelay")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinimumRebaseDelay is a free data retrieval call binding the contract method 0x45a7c98b.
//
// Solidity: function minimumRebaseDelay() view returns(uint256)
func (_Rebaser *RebaserSession) MinimumRebaseDelay() (*big.Int, error) {
	return _Rebaser.Contract.MinimumRebaseDelay(&_Rebaser.CallOpts)
}

// MinimumRebaseDelay is a free data retrieval call binding the contract method 0x45a7c98b.
//
// Solidity: function minimumRebaseDelay() view returns(uint256)
func (_Rebaser *RebaserCallerSession) MinimumRebaseDelay() (*big.Int, error) {
	return _Rebaser.Contract.MinimumRebaseDelay(&_Rebaser.CallOpts)
}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_Rebaser *RebaserCaller) PendingGov(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "pendingGov")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_Rebaser *RebaserSession) PendingGov() (common.Address, error) {
	return _Rebaser.Contract.PendingGov(&_Rebaser.CallOpts)
}

// PendingGov is a free data retrieval call binding the contract method 0x25240810.
//
// Solidity: function pendingGov() view returns(address)
func (_Rebaser *RebaserCallerSession) PendingGov() (common.Address, error) {
	return _Rebaser.Contract.PendingGov(&_Rebaser.CallOpts)
}

// Rebaser is a free data retrieval call binding the contract method 0x11fd8a83.
//
// Solidity: function rebaser() view returns(address)
func (_Rebaser *RebaserCaller) Rebaser(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "rebaser")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Rebaser is a free data retrieval call binding the contract method 0x11fd8a83.
//
// Solidity: function rebaser() view returns(address)
func (_Rebaser *RebaserSession) Rebaser() (common.Address, error) {
	return _Rebaser.Contract.Rebaser(&_Rebaser.CallOpts)
}

// Rebaser is a free data retrieval call binding the contract method 0x11fd8a83.
//
// Solidity: function rebaser() view returns(address)
func (_Rebaser *RebaserCallerSession) Rebaser() (common.Address, error) {
	return _Rebaser.Contract.Rebaser(&_Rebaser.CallOpts)
}

// Stflip is a free data retrieval call binding the contract method 0xf025b209.
//
// Solidity: function stflip() view returns(address)
func (_Rebaser *RebaserCaller) Stflip(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Rebaser.contract.Call(opts, &out, "stflip")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Stflip is a free data retrieval call binding the contract method 0xf025b209.
//
// Solidity: function stflip() view returns(address)
func (_Rebaser *RebaserSession) Stflip() (common.Address, error) {
	return _Rebaser.Contract.Stflip(&_Rebaser.CallOpts)
}

// Stflip is a free data retrieval call binding the contract method 0xf025b209.
//
// Solidity: function stflip() view returns(address)
func (_Rebaser *RebaserCallerSession) Stflip() (common.Address, error) {
	return _Rebaser.Contract.Stflip(&_Rebaser.CallOpts)
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_Rebaser *RebaserTransactor) AcceptGov(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Rebaser.contract.Transact(opts, "_acceptGov")
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_Rebaser *RebaserSession) AcceptGov() (*types.Transaction, error) {
	return _Rebaser.Contract.AcceptGov(&_Rebaser.TransactOpts)
}

// AcceptGov is a paid mutator transaction binding the contract method 0x4bda2e20.
//
// Solidity: function _acceptGov() returns()
func (_Rebaser *RebaserTransactorSession) AcceptGov() (*types.Transaction, error) {
	return _Rebaser.Contract.AcceptGov(&_Rebaser.TransactOpts)
}

// SetMaximumRebaseChange is a paid mutator transaction binding the contract method 0x2f62f883.
//
// Solidity: function _setMaximumRebaseChange(uint256 newMaximumRebaseChange) returns()
func (_Rebaser *RebaserTransactor) SetMaximumRebaseChange(opts *bind.TransactOpts, newMaximumRebaseChange *big.Int) (*types.Transaction, error) {
	return _Rebaser.contract.Transact(opts, "_setMaximumRebaseChange", newMaximumRebaseChange)
}

// SetMaximumRebaseChange is a paid mutator transaction binding the contract method 0x2f62f883.
//
// Solidity: function _setMaximumRebaseChange(uint256 newMaximumRebaseChange) returns()
func (_Rebaser *RebaserSession) SetMaximumRebaseChange(newMaximumRebaseChange *big.Int) (*types.Transaction, error) {
	return _Rebaser.Contract.SetMaximumRebaseChange(&_Rebaser.TransactOpts, newMaximumRebaseChange)
}

// SetMaximumRebaseChange is a paid mutator transaction binding the contract method 0x2f62f883.
//
// Solidity: function _setMaximumRebaseChange(uint256 newMaximumRebaseChange) returns()
func (_Rebaser *RebaserTransactorSession) SetMaximumRebaseChange(newMaximumRebaseChange *big.Int) (*types.Transaction, error) {
	return _Rebaser.Contract.SetMaximumRebaseChange(&_Rebaser.TransactOpts, newMaximumRebaseChange)
}

// SetMinimumRebaseDelay is a paid mutator transaction binding the contract method 0x2e3e363b.
//
// Solidity: function _setMinimumRebaseDelay(uint256 newMinimumRebaseDelay) returns()
func (_Rebaser *RebaserTransactor) SetMinimumRebaseDelay(opts *bind.TransactOpts, newMinimumRebaseDelay *big.Int) (*types.Transaction, error) {
	return _Rebaser.contract.Transact(opts, "_setMinimumRebaseDelay", newMinimumRebaseDelay)
}

// SetMinimumRebaseDelay is a paid mutator transaction binding the contract method 0x2e3e363b.
//
// Solidity: function _setMinimumRebaseDelay(uint256 newMinimumRebaseDelay) returns()
func (_Rebaser *RebaserSession) SetMinimumRebaseDelay(newMinimumRebaseDelay *big.Int) (*types.Transaction, error) {
	return _Rebaser.Contract.SetMinimumRebaseDelay(&_Rebaser.TransactOpts, newMinimumRebaseDelay)
}

// SetMinimumRebaseDelay is a paid mutator transaction binding the contract method 0x2e3e363b.
//
// Solidity: function _setMinimumRebaseDelay(uint256 newMinimumRebaseDelay) returns()
func (_Rebaser *RebaserTransactorSession) SetMinimumRebaseDelay(newMinimumRebaseDelay *big.Int) (*types.Transaction, error) {
	return _Rebaser.Contract.SetMinimumRebaseDelay(&_Rebaser.TransactOpts, newMinimumRebaseDelay)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_Rebaser *RebaserTransactor) SetPendingGov(opts *bind.TransactOpts, pendingGov_ common.Address) (*types.Transaction, error) {
	return _Rebaser.contract.Transact(opts, "_setPendingGov", pendingGov_)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_Rebaser *RebaserSession) SetPendingGov(pendingGov_ common.Address) (*types.Transaction, error) {
	return _Rebaser.Contract.SetPendingGov(&_Rebaser.TransactOpts, pendingGov_)
}

// SetPendingGov is a paid mutator transaction binding the contract method 0x73f03dff.
//
// Solidity: function _setPendingGov(address pendingGov_) returns()
func (_Rebaser *RebaserTransactorSession) SetPendingGov(pendingGov_ common.Address) (*types.Transaction, error) {
	return _Rebaser.Contract.SetPendingGov(&_Rebaser.TransactOpts, pendingGov_)
}

// SetRebaser is a paid mutator transaction binding the contract method 0xfa8f3455.
//
// Solidity: function _setRebaser(address rebaser_) returns()
func (_Rebaser *RebaserTransactor) SetRebaser(opts *bind.TransactOpts, rebaser_ common.Address) (*types.Transaction, error) {
	return _Rebaser.contract.Transact(opts, "_setRebaser", rebaser_)
}

// SetRebaser is a paid mutator transaction binding the contract method 0xfa8f3455.
//
// Solidity: function _setRebaser(address rebaser_) returns()
func (_Rebaser *RebaserSession) SetRebaser(rebaser_ common.Address) (*types.Transaction, error) {
	return _Rebaser.Contract.SetRebaser(&_Rebaser.TransactOpts, rebaser_)
}

// SetRebaser is a paid mutator transaction binding the contract method 0xfa8f3455.
//
// Solidity: function _setRebaser(address rebaser_) returns()
func (_Rebaser *RebaserTransactorSession) SetRebaser(rebaser_ common.Address) (*types.Transaction, error) {
	return _Rebaser.Contract.SetRebaser(&_Rebaser.TransactOpts, rebaser_)
}

// SetRebase is a paid mutator transaction binding the contract method 0xaacffefb.
//
// Solidity: function setRebase(uint256 epoch, uint256 value) returns(uint256)
func (_Rebaser *RebaserTransactor) SetRebase(opts *bind.TransactOpts, epoch *big.Int, value *big.Int) (*types.Transaction, error) {
	return _Rebaser.contract.Transact(opts, "setRebase", epoch, value)
}

// SetRebase is a paid mutator transaction binding the contract method 0xaacffefb.
//
// Solidity: function setRebase(uint256 epoch, uint256 value) returns(uint256)
func (_Rebaser *RebaserSession) SetRebase(epoch *big.Int, value *big.Int) (*types.Transaction, error) {
	return _Rebaser.Contract.SetRebase(&_Rebaser.TransactOpts, epoch, value)
}

// SetRebase is a paid mutator transaction binding the contract method 0xaacffefb.
//
// Solidity: function setRebase(uint256 epoch, uint256 value) returns(uint256)
func (_Rebaser *RebaserTransactorSession) SetRebase(epoch *big.Int, value *big.Int) (*types.Transaction, error) {
	return _Rebaser.Contract.SetRebase(&_Rebaser.TransactOpts, epoch, value)
}

// RebaserNewGovIterator is returned from FilterNewGov and is used to iterate over the raw logs and unpacked data for NewGov events raised by the Rebaser contract.
type RebaserNewGovIterator struct {
	Event *RebaserNewGov // Event containing the contract specifics and raw log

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
func (it *RebaserNewGovIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RebaserNewGov)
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
		it.Event = new(RebaserNewGov)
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
func (it *RebaserNewGovIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RebaserNewGovIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RebaserNewGov represents a NewGov event raised by the Rebaser contract.
type RebaserNewGov struct {
	OldGov common.Address
	NewGov common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterNewGov is a free log retrieval operation binding the contract event 0x1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d5523.
//
// Solidity: event NewGov(address oldGov, address newGov)
func (_Rebaser *RebaserFilterer) FilterNewGov(opts *bind.FilterOpts) (*RebaserNewGovIterator, error) {

	logs, sub, err := _Rebaser.contract.FilterLogs(opts, "NewGov")
	if err != nil {
		return nil, err
	}
	return &RebaserNewGovIterator{contract: _Rebaser.contract, event: "NewGov", logs: logs, sub: sub}, nil
}

// WatchNewGov is a free log subscription operation binding the contract event 0x1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d5523.
//
// Solidity: event NewGov(address oldGov, address newGov)
func (_Rebaser *RebaserFilterer) WatchNewGov(opts *bind.WatchOpts, sink chan<- *RebaserNewGov) (event.Subscription, error) {

	logs, sub, err := _Rebaser.contract.WatchLogs(opts, "NewGov")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RebaserNewGov)
				if err := _Rebaser.contract.UnpackLog(event, "NewGov", log); err != nil {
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
func (_Rebaser *RebaserFilterer) ParseNewGov(log types.Log) (*RebaserNewGov, error) {
	event := new(RebaserNewGov)
	if err := _Rebaser.contract.UnpackLog(event, "NewGov", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RebaserNewPendingGovIterator is returned from FilterNewPendingGov and is used to iterate over the raw logs and unpacked data for NewPendingGov events raised by the Rebaser contract.
type RebaserNewPendingGovIterator struct {
	Event *RebaserNewPendingGov // Event containing the contract specifics and raw log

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
func (it *RebaserNewPendingGovIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RebaserNewPendingGov)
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
		it.Event = new(RebaserNewPendingGov)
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
func (it *RebaserNewPendingGovIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RebaserNewPendingGovIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RebaserNewPendingGov represents a NewPendingGov event raised by the Rebaser contract.
type RebaserNewPendingGov struct {
	OldPendingGov common.Address
	NewPendingGov common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterNewPendingGov is a free log retrieval operation binding the contract event 0x6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e.
//
// Solidity: event NewPendingGov(address oldPendingGov, address newPendingGov)
func (_Rebaser *RebaserFilterer) FilterNewPendingGov(opts *bind.FilterOpts) (*RebaserNewPendingGovIterator, error) {

	logs, sub, err := _Rebaser.contract.FilterLogs(opts, "NewPendingGov")
	if err != nil {
		return nil, err
	}
	return &RebaserNewPendingGovIterator{contract: _Rebaser.contract, event: "NewPendingGov", logs: logs, sub: sub}, nil
}

// WatchNewPendingGov is a free log subscription operation binding the contract event 0x6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e.
//
// Solidity: event NewPendingGov(address oldPendingGov, address newPendingGov)
func (_Rebaser *RebaserFilterer) WatchNewPendingGov(opts *bind.WatchOpts, sink chan<- *RebaserNewPendingGov) (event.Subscription, error) {

	logs, sub, err := _Rebaser.contract.WatchLogs(opts, "NewPendingGov")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RebaserNewPendingGov)
				if err := _Rebaser.contract.UnpackLog(event, "NewPendingGov", log); err != nil {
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
func (_Rebaser *RebaserFilterer) ParseNewPendingGov(log types.Log) (*RebaserNewPendingGov, error) {
	event := new(RebaserNewPendingGov)
	if err := _Rebaser.contract.UnpackLog(event, "NewPendingGov", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RebaserNewRebaserIterator is returned from FilterNewRebaser and is used to iterate over the raw logs and unpacked data for NewRebaser events raised by the Rebaser contract.
type RebaserNewRebaserIterator struct {
	Event *RebaserNewRebaser // Event containing the contract specifics and raw log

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
func (it *RebaserNewRebaserIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RebaserNewRebaser)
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
		it.Event = new(RebaserNewRebaser)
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
func (it *RebaserNewRebaserIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RebaserNewRebaserIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RebaserNewRebaser represents a NewRebaser event raised by the Rebaser contract.
type RebaserNewRebaser struct {
	OldRebaser common.Address
	NewRebaser common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterNewRebaser is a free log retrieval operation binding the contract event 0x51f448520e2183de499e224808a409ee01a1f380edb2e8497572320c15030545.
//
// Solidity: event NewRebaser(address oldRebaser, address newRebaser)
func (_Rebaser *RebaserFilterer) FilterNewRebaser(opts *bind.FilterOpts) (*RebaserNewRebaserIterator, error) {

	logs, sub, err := _Rebaser.contract.FilterLogs(opts, "NewRebaser")
	if err != nil {
		return nil, err
	}
	return &RebaserNewRebaserIterator{contract: _Rebaser.contract, event: "NewRebaser", logs: logs, sub: sub}, nil
}

// WatchNewRebaser is a free log subscription operation binding the contract event 0x51f448520e2183de499e224808a409ee01a1f380edb2e8497572320c15030545.
//
// Solidity: event NewRebaser(address oldRebaser, address newRebaser)
func (_Rebaser *RebaserFilterer) WatchNewRebaser(opts *bind.WatchOpts, sink chan<- *RebaserNewRebaser) (event.Subscription, error) {

	logs, sub, err := _Rebaser.contract.WatchLogs(opts, "NewRebaser")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RebaserNewRebaser)
				if err := _Rebaser.contract.UnpackLog(event, "NewRebaser", log); err != nil {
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
func (_Rebaser *RebaserFilterer) ParseNewRebaser(log types.Log) (*RebaserNewRebaser, error) {
	event := new(RebaserNewRebaser)
	if err := _Rebaser.contract.UnpackLog(event, "NewRebaser", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RebaserSetRebaseIterator is returned from FilterSetRebase and is used to iterate over the raw logs and unpacked data for SetRebase events raised by the Rebaser contract.
type RebaserSetRebaseIterator struct {
	Event *RebaserSetRebase // Event containing the contract specifics and raw log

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
func (it *RebaserSetRebaseIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RebaserSetRebase)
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
		it.Event = new(RebaserSetRebase)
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
func (it *RebaserSetRebaseIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RebaserSetRebaseIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RebaserSetRebase represents a SetRebase event raised by the Rebaser contract.
type RebaserSetRebase struct {
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSetRebase is a free log retrieval operation binding the contract event 0x173b18da4007c3db4cceb42015682657e8462b6fc5c25238c2bfe035a6946c31.
//
// Solidity: event SetRebase(address to, uint256 amount)
func (_Rebaser *RebaserFilterer) FilterSetRebase(opts *bind.FilterOpts) (*RebaserSetRebaseIterator, error) {

	logs, sub, err := _Rebaser.contract.FilterLogs(opts, "SetRebase")
	if err != nil {
		return nil, err
	}
	return &RebaserSetRebaseIterator{contract: _Rebaser.contract, event: "SetRebase", logs: logs, sub: sub}, nil
}

// WatchSetRebase is a free log subscription operation binding the contract event 0x173b18da4007c3db4cceb42015682657e8462b6fc5c25238c2bfe035a6946c31.
//
// Solidity: event SetRebase(address to, uint256 amount)
func (_Rebaser *RebaserFilterer) WatchSetRebase(opts *bind.WatchOpts, sink chan<- *RebaserSetRebase) (event.Subscription, error) {

	logs, sub, err := _Rebaser.contract.WatchLogs(opts, "SetRebase")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RebaserSetRebase)
				if err := _Rebaser.contract.UnpackLog(event, "SetRebase", log); err != nil {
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

// ParseSetRebase is a log parse operation binding the contract event 0x173b18da4007c3db4cceb42015682657e8462b6fc5c25238c2bfe035a6946c31.
//
// Solidity: event SetRebase(address to, uint256 amount)
func (_Rebaser *RebaserFilterer) ParseSetRebase(log types.Log) (*RebaserSetRebase, error) {
	event := new(RebaserSetRebase)
	if err := _Rebaser.contract.UnpackLog(event, "SetRebase", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
