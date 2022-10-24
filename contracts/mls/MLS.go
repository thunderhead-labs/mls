// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package MLS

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
	Bin: "0x6080604052670de0b6b3a7640000600a5534801561001c57600080fd5b5033600660006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff16021790555033600460016101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550614955806100ae6000396000f3fe608060405234801561001057600080fd5b50600436106102745760003560e01c80634bda2e2011610151578063aacffefb116100c3578063dd62ed3e11610087578063dd62ed3e146107c9578063dee27b23146107f9578063ec342ad014610829578063f18d9b6314610847578063fa8f345514610877578063fcd3533c1461089357610274565b8063aacffefb146106ff578063b5bf15e51461072f578063b6fa85761461075f578063cea9d26f1461077d578063d505accf146107ad57610274565b80637af548c1116101155780637af548c1146106035780637ecebe001461063357806395d89b411461066357806397d63f9314610681578063a457c2d71461069f578063a9059cbb146106cf57610274565b80634bda2e201461057357806364dd48f51461057d5780636c9452211461059b57806370a08231146105b757806373f03dff146105e757610274565b80632373f091116101ea578063313ce567116101ae578063313ce5671461048b57806334c176b0146104a95780633644e515146104c557806339509351146104e35780633af9e6691461051357806340c10f191461054357610274565b80632373f091146103e557806323b872dd14610401578063252408101461043157806327810b6e1461044f57806330adf81f1461046d57610274565b806311d3e6c41161023c57806311d3e6c41461033357806311fd8a831461035157806312d43a511461036f5780631624f6c61461038d57806318160ddd146103a957806320606b70146103c757610274565b8063054f7d9c1461027957806306fdde031461029757806307546172146102b5578063095ea7b3146102d357806309c8640314610303575b600080fd5b6102816108c3565b60405161028e9190613f14565b60405180910390f35b61029f6108d6565b6040516102ac9190614035565b60405180910390f35b6102bd610964565b6040516102ca9190613e70565b60405180910390f35b6102ed60048036038101906102e89190613812565b61098a565b6040516102fa9190613f14565b60405180910390f35b61031d600480360381019061031891906139ea565b610a7c565b60405161032a91906141d7565b60405180910390f35b61033b610a8e565b60405161034891906141d7565b60405180910390f35b610359610a9d565b6040516103669190613e70565b60405180910390f35b610377610ac3565b6040516103849190613e70565b60405180910390f35b6103a760048036038101906103a291906138ac565b610ae9565b005b6103b1610bdd565b6040516103be91906141d7565b60405180910390f35b6103cf610be3565b6040516103dc9190613f2f565b60405180910390f35b6103ff60048036038101906103fa91906136b0565b610c07565b005b61041b6004803603810190610416919061371d565b610ce4565b6040516104289190613f14565b60405180910390f35b610439611068565b6040516104469190613e70565b60405180910390f35b61045761108e565b6040516104649190613e70565b60405180910390f35b6104756110b4565b6040516104829190613f2f565b60405180910390f35b6104936110db565b6040516104a09190614229565b60405180910390f35b6104c360048036038101906104be91906136b0565b6110ee565b005b6104cd6111ed565b6040516104da9190613f2f565b60405180910390f35b6104fd60048036038101906104f89190613812565b6111f3565b60405161050a9190613f14565b60405180910390f35b61052d600480360381019061052891906136b0565b611444565b60405161053a91906141d7565b60405180910390f35b61055d60048036038101906105589190613812565b61148d565b60405161056a9190613f14565b60405180910390f35b61057b61158b565b005b610585611745565b60405161059291906141d7565b60405180910390f35b6105b560048036038101906105b09190613937565b611753565b005b6105d160048036038101906105cc91906136b0565b611894565b6040516105de91906141d7565b60405180910390f35b61060160048036038101906105fc91906136b0565b6118e5565b005b61061d60048036038101906106189190613a97565b6119e4565b60405161062a91906141d7565b60405180910390f35b61064d600480360381019061064891906136b0565b611bc7565b60405161065a91906141d7565b60405180910390f35b61066b611bdf565b6040516106789190614035565b60405180910390f35b610689611c6d565b60405161069691906141d7565b60405180910390f35b6106b960048036038101906106b49190613812565b611c73565b6040516106c69190613f14565b60405180910390f35b6106e960048036038101906106e49190613812565b611f59565b6040516106f69190613f14565b60405180910390f35b61071960048036038101906107149190613a57565b6121cd565b60405161072691906141d7565b60405180910390f35b61074960048036038101906107449190613852565b61230e565b6040516107569190613f14565b60405180910390f35b61076761238d565b60405161077491906141d7565b60405180910390f35b6107976004803603810190610792919061371d565b612393565b6040516107a49190613f14565b60405180910390f35b6107c760048036038101906107c29190613770565b612405565b005b6107e360048036038101906107de91906136dd565b61278e565b6040516107f091906141d7565b60405180910390f35b610813600480360381019061080e919061371d565b612815565b6040516108209190613f14565b60405180910390f35b610831612a8e565b60405161083e91906141d7565b60405180910390f35b610861600480360381019061085c91906139ea565b612a9a565b60405161086e91906141d7565b60405180910390f35b610891600480360381019061088c91906136b0565b612aac565b005b6108ad60048036038101906108a89190613a17565b612bab565b6040516108ba9190613f14565b60405180910390f35b600e60009054906101000a900460ff1681565b600280546108e3906144b4565b80601f016020809104026020016040519081016040528092919081815260200182805461090f906144b4565b801561095c5780601f106109315761010080835404028352916020019161095c565b820191906000526020600020905b81548152906001019060200180831161093f57829003601f168201915b505050505081565b600860009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600081600c60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060008573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055508273ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b92584604051610a6a91906141d7565b60405180910390a36001905092915050565b6000610a8782612c16565b9050919050565b6000610a98612c50565b905090565b600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610b4357600080fd5b670de0b6b3a7640000600a5414610b8f576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610b86906140b7565b60405180910390fd5b8260029080519060200190610ba592919061351f565b508160039080519060200190610bbc92919061351f565b5080600460006101000a81548160ff021916908360ff160217905550505050565b60095481565b7f8cad95687ba82c2ce50e74f7b754645e5117c3a5bec8151c0726d5857980a86681565b600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610c6157600080fd5b600081905081600860006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f0b5e7be615a67a819aff3f47c967d1535cead1b98db60fafdcbf22dcaa8fa5a98183604051610cd8929190613e8b565b60405180910390a15050565b600082600073ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff161415610d2157600080fd5b3073ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff161415610d5a57600080fd5b60001515600e60009054906101000a900460ff16151514610db0576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610da790614177565b60405180910390fd5b610e3f83600c60008873ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054612c8590919063ffffffff16565b600c60008773ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055506000610eca84612c16565b9050610f1e81600b60008973ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054612c8590919063ffffffff16565b600b60008873ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002081905550610fb381600b60008873ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054612ccf90919063ffffffff16565b600b60008773ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055508473ffffffffffffffffffffffffffffffffffffffff168673ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef8660405161105391906141d7565b60405180910390a36001925050509392505050565b600560009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b7f6e71edae12b1b97f4d1f60370fef10105fa2faae0126114a169c64845d6126c960001b81565b600460009054906101000a900460ff1681565b600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461114857600080fd5b6000600760009054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905081600760006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507fac2c06b3d791902c7614efa70f7dd28e256a2c15bb89b24bfaab6d52423483a881836040516111e1929190613e8b565b60405180910390a15050565b600f5481565b6000801515600e60009054906101000a900460ff1615151461124a576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161124190614177565b60405180910390fd5b6112d982600c60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060008673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054612ccf90919063ffffffff16565b600c60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060008573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055508273ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925600c60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060008773ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020016000205460405161143291906141d7565b60405180910390a36001905092915050565b6000600b60008373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020549050919050565b6000600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614806115385750600860009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16145b611577576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161156e90614137565b60405180910390fd5b6115818383612d2d565b6001905092915050565b600560009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461161b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161161290614117565b60405180910390fd5b6000600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff169050600560009054906101000a900473ffffffffffffffffffffffffffffffffffffffff16600460016101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055506000600560006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f1f14cfc03e486d23acee577b07bc0b3b23f4888c91fcdba5e0fef5a2549d552381600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1660405161173a929190613e8b565b60405180910390a150565b69d3c21bcecceda100000081565b600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146117ad57600080fd5b6117b8858585610ae9565b670de0b6b3a7640000600a819055506117d081612c16565b600d8190555080600981905550600d54600b60008473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055507f8cad95687ba82c2ce50e74f7b754645e5117c3a5bec8151c0726d5857980a86660026040516118539190613e22565b60405180910390206003306040516020016118719493929190613fab565b60405160208183030381529060405280519060200120600f819055505050505050565b60006118de600b60008473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054612ef5565b9050919050565b600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461193f57600080fd5b6000600560009054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905081600560006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f6163d5b9efd962645dd649e6e48a61bcb0f9df00997a2398b80d135a9ab0c61e81836040516119d8929190613e8b565b60405180910390a15050565b6000600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614611a4057600080fd5b6000831415611a92577fc6642d24d84e7f3d36ca39f5cce10e75639d9b158d5193aa350e2f900653e4c084600a54600a54604051611a80939291906141f2565b60405180910390a16009549050611bc0565b6000600a54905082611af257611ae7670de0b6b3a7640000611ad9611ac887670de0b6b3a7640000612c8590919063ffffffff16565b600a54612f2f90919063ffffffff16565b612faa90919063ffffffff16565b600a81905550611b6b565b6000611b3d670de0b6b3a7640000611b2f611b1e88670de0b6b3a7640000612ccf90919063ffffffff16565b600a54612f2f90919063ffffffff16565b612faa90919063ffffffff16565b9050611b47612c50565b811015611b5a5780600a81905550611b69565b611b62612c50565b600a819055505b505b611b76600d54612ef5565b6009819055507fc6642d24d84e7f3d36ca39f5cce10e75639d9b158d5193aa350e2f900653e4c08582600a54604051611bb1939291906141f2565b60405180910390a16009549150505b9392505050565b60006020528060005260406000206000915090505481565b60038054611bec906144b4565b80601f0160208091040260200160405190810160405280929190818152602001828054611c18906144b4565b8015611c655780601f10611c3a57610100808354040283529160200191611c65565b820191906000526020600020905b815481529060010190602001808311611c4857829003601f168201915b505050505081565b600d5481565b6000801515600e60009054906101000a900460ff16151514611cca576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401611cc190614177565b60405180910390fd5b6000600c60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060008573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020549050808310611dd9576000600c60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060008673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002081905550611e6d565b611dec8382612c8590919063ffffffff16565b600c60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060008673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055505b8373ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925600c60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060008873ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054604051611f4691906141d7565b60405180910390a3600191505092915050565b600082600073ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff161415611f9657600080fd5b3073ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff161415611fcf57600080fd5b60001515600e60009054906101000a900460ff16151514612025576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161201c90614177565b60405180910390fd5b600061203084612c16565b905061208481600b60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054612c8590919063ffffffff16565b600b60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff1681526020019081526020016000208190555061211981600b60008873ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054612ccf90919063ffffffff16565b600b60008773ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055508473ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef866040516121b991906141d7565b60405180910390a360019250505092915050565b6000600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461222957600080fd5b600a5482141561227c577fc6642d24d84e7f3d36ca39f5cce10e75639d9b158d5193aa350e2f900653e4c083600a54600a5460405161226a939291906141f2565b60405180910390a16009549050612308565b6000600a5490506000839050612290612c50565b8110156122a35783600a819055506122b2565b6122ab612c50565b600a819055505b6122bd600d54612ef5565b6009819055507fc6642d24d84e7f3d36ca39f5cce10e75639d9b158d5193aa350e2f900653e4c08583600a546040516122f8939291906141f2565b60405180910390a1600954925050505b92915050565b6000600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461236a57600080fd5b81600e60006101000a81548160ff02191690831515021790555060019050919050565b600a5481565b6000600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146123ef57600080fd5b6123fa848484612ff4565b600190509392505050565b60001515600e60009054906101000a900460ff1615151461245b576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161245290614177565b60405180910390fd5b8342111561249e576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401612495906140d7565b60405180910390fd5b6000600f547f6e71edae12b1b97f4d1f60370fef10105fa2faae0126114a169c64845d6126c960001b8989896000808e73ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020600081548092919061251990614517565b919050558a60405160200161253396959493929190613f4a565b6040516020818303038152906040528051906020012060405160200161255a929190613e39565b604051602081830303815290604052805190602001209050600073ffffffffffffffffffffffffffffffffffffffff168873ffffffffffffffffffffffffffffffffffffffff1614156125e2576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016125d990614057565b60405180910390fd5b600181858585604051600081526020016040526040516126059493929190613ff0565b6020604051602081039080840390855afa158015612627573d6000803e3d6000fd5b5050506020604051035173ffffffffffffffffffffffffffffffffffffffff168873ffffffffffffffffffffffffffffffffffffffff161461269e576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161269590614097565b60405180910390fd5b85600c60008a73ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060008973ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055508673ffffffffffffffffffffffffffffffffffffffff168873ffffffffffffffffffffffffffffffffffffffff167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b9258860405161277c91906141d7565b60405180910390a35050505050505050565b6000600c60008473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060008373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054905092915050565b600082600073ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16141561285257600080fd5b3073ffffffffffffffffffffffffffffffffffffffff168173ffffffffffffffffffffffffffffffffffffffff16141561288b57600080fd5b600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff16146128e557600080fd5b60006128f084612c16565b905061294481600b60008973ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054612c8590919063ffffffff16565b600b60008873ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055506129d981600b60008873ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054612ccf90919063ffffffff16565b600b60008773ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055508473ffffffffffffffffffffffffffffffffffffffff168673ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef86604051612a7991906141d7565b60405180910390a36001925050509392505050565b670de0b6b3a764000081565b6000612aa582612ef5565b9050919050565b600460019054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614612b0657600080fd5b6000600660009054906101000a900473ffffffffffffffffffffffffffffffffffffffff16905081600660006101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff1602179055507f51f448520e2183de499e224808a409ee01a1f380edb2e8497572320c150305458183604051612b9f929190613e8b565b60405180910390a15050565b6000801515600e60009054906101000a900460ff16151514612c02576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401612bf990614177565b60405180910390fd5b612c0c838361307a565b6001905092915050565b6000612c49600a54612c3b69d3c21bcecceda100000085612f2f90919063ffffffff16565b612faa90919063ffffffff16565b9050919050565b6000600d547fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff612c809190614342565b905090565b6000612cc783836040518060400160405280601e81526020017f536166654d6174683a207375627472616374696f6e206f766572666c6f770000815250613244565b905092915050565b6000808284612cde91906142ec565b905083811015612d23576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401612d1a90614077565b60405180910390fd5b8091505092915050565b612d4281600954612ccf90919063ffffffff16565b6009819055506000612d5382612c16565b9050612d6a81600d54612ccf90919063ffffffff16565b600d81905550612d78612c50565b600a541115612dbc576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401612db3906141b7565b60405180910390fd5b612e0e81600b60008673ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054612ccf90919063ffffffff16565b600b60008573ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055507f0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d41213968858383604051612e82929190613eb4565b60405180910390a18273ffffffffffffffffffffffffffffffffffffffff16600073ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef84604051612ee891906141d7565b60405180910390a3505050565b6000612f2869d3c21bcecceda1000000612f1a600a5485612f2f90919063ffffffff16565b612faa90919063ffffffff16565b9050919050565b600080831415612f425760009050612fa4565b60008284612f509190614373565b9050828482612f5f9190614342565b14612f9f576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401612f96906140f7565b60405180910390fd5b809150505b92915050565b6000612fec83836040518060400160405280601a81526020017f536166654d6174683a206469766973696f6e206279207a65726f0000000000008152506132a8565b905092915050565b6130758363a9059cbb60e01b8484604051602401613013929190613eb4565b604051602081830303815290604052907bffffffffffffffffffffffffffffffffffffffffffffffffffffffff19166020820180517bffffffffffffffffffffffffffffffffffffffffffffffffffffffff838183161783525050505061330b565b505050565b61308f82600954612c8590919063ffffffff16565b60098190555060006130a083612c16565b90506130b781600d54612c8590919063ffffffff16565b600d819055506130c5612c50565b600a541115613109576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401613100906141b7565b60405180910390fd5b61315b81600b60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002054612c8590919063ffffffff16565b600b60003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff168152602001908152602001600020819055507fdbdf9b8e4b75e75b162d151ec8fc7f0561cabab5fcccfa2600be62223e4300c43384846040516131d193929190613edd565b60405180910390a1600073ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef8560405161323791906141d7565b60405180910390a3505050565b600083831115829061328c576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016132839190614035565b60405180910390fd5b506000838561329b91906143cd565b9050809150509392505050565b600080831182906132ef576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016132e69190614035565b60405180910390fd5b50600083856132fe9190614342565b9050809150509392505050565b600061336d826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c65648152508573ffffffffffffffffffffffffffffffffffffffff166133d29092919063ffffffff16565b90506000815111156133cd578080602001905181019061338d919061387f565b6133cc576040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016133c390614197565b60405180910390fd5b5b505050565b60606133e184846000856133ea565b90509392505050565b60606133f58561350c565b613434576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161342b90614157565b60405180910390fd5b6000808673ffffffffffffffffffffffffffffffffffffffff16858760405161345d9190613e0b565b60006040518083038185875af1925050503d806000811461349a576040519150601f19603f3d011682016040523d82523d6000602084013e61349f565b606091505b509150915081156134b4578092505050613504565b6000815111156134c75780518082602001fd5b836040517f08c379a00000000000000000000000000000000000000000000000000000000081526004016134fb9190614035565b60405180910390fd5b949350505050565b600080823b905060008111915050919050565b82805461352b906144b4565b90600052602060002090601f01602090048101928261354d5760008555613594565b82601f1061356657805160ff1916838001178555613594565b82800160010185558215613594579182015b82811115613593578251825591602001919060010190613578565b5b5090506135a191906135a5565b5090565b5b808211156135be5760008160009055506001016135a6565b5090565b60006135d56135d084614269565b614244565b9050828152602081018484840111156135f1576135f061462b565b5b6135fc848285614472565b509392505050565b600081359050613613816148ac565b92915050565b600081359050613628816148c3565b92915050565b60008151905061363d816148c3565b92915050565b600081359050613652816148da565b92915050565b600082601f83011261366d5761366c614626565b5b813561367d8482602086016135c2565b91505092915050565b600081359050613695816148f1565b92915050565b6000813590506136aa81614908565b92915050565b6000602082840312156136c6576136c5614635565b5b60006136d484828501613604565b91505092915050565b600080604083850312156136f4576136f3614635565b5b600061370285828601613604565b925050602061371385828601613604565b9150509250929050565b60008060006060848603121561373657613735614635565b5b600061374486828701613604565b935050602061375586828701613604565b925050604061376686828701613686565b9150509250925092565b600080600080600080600060e0888a03121561378f5761378e614635565b5b600061379d8a828b01613604565b97505060206137ae8a828b01613604565b96505060406137bf8a828b01613686565b95505060606137d08a828b01613686565b94505060806137e18a828b0161369b565b93505060a06137f28a828b01613643565b92505060c06138038a828b01613643565b91505092959891949750929550565b6000806040838503121561382957613828614635565b5b600061383785828601613604565b925050602061384885828601613686565b9150509250929050565b60006020828403121561386857613867614635565b5b600061387684828501613619565b91505092915050565b60006020828403121561389557613894614635565b5b60006138a38482850161362e565b91505092915050565b6000806000606084860312156138c5576138c4614635565b5b600084013567ffffffffffffffff8111156138e3576138e2614630565b5b6138ef86828701613658565b935050602084013567ffffffffffffffff8111156139105761390f614630565b5b61391c86828701613658565b925050604061392d8682870161369b565b9150509250925092565b600080600080600060a0868803121561395357613952614635565b5b600086013567ffffffffffffffff81111561397157613970614630565b5b61397d88828901613658565b955050602086013567ffffffffffffffff81111561399e5761399d614630565b5b6139aa88828901613658565b94505060406139bb8882890161369b565b93505060606139cc88828901613604565b92505060806139dd88828901613686565b9150509295509295909350565b600060208284031215613a00576139ff614635565b5b6000613a0e84828501613686565b91505092915050565b60008060408385031215613a2e57613a2d614635565b5b6000613a3c85828601613686565b9250506020613a4d85828601613604565b9150509250929050565b60008060408385031215613a6e57613a6d614635565b5b6000613a7c85828601613686565b9250506020613a8d85828601613686565b9150509250929050565b600080600060608486031215613ab057613aaf614635565b5b6000613abe86828701613686565b9350506020613acf86828701613686565b9250506040613ae086828701613619565b9150509250925092565b613af381614401565b82525050565b613b0281614413565b82525050565b613b118161441f565b82525050565b613b28613b238261441f565b614560565b82525050565b6000613b39826142af565b613b4381856142c5565b9350613b53818560208601614481565b80840191505092915050565b60008154613b6c816144b4565b613b7681866142c5565b94506001821660008114613b915760018114613ba257613bd5565b60ff19831686528186019350613bd5565b613bab8561429a565b60005b83811015613bcd57815481890152600182019150602081019050613bae565b838801955050505b50505092915050565b613be781614460565b82525050565b6000613bf8826142ba565b613c0281856142d0565b9350613c12818560208601614481565b613c1b8161463a565b840191505092915050565b6000613c336015836142d0565b9150613c3e8261464b565b602082019050919050565b6000613c566002836142e1565b9150613c6182614674565b600282019050919050565b6000613c79601b836142d0565b9150613c848261469d565b602082019050919050565b6000613c9c6012836142d0565b9150613ca7826146c6565b602082019050919050565b6000613cbf6013836142d0565b9150613cca826146ef565b602082019050919050565b6000613ce26012836142d0565b9150613ced82614718565b602082019050919050565b6000613d056021836142d0565b9150613d1082614741565b604082019050919050565b6000613d286008836142d0565b9150613d3382614790565b602082019050919050565b6000613d4b600a836142d0565b9150613d56826147b9565b602082019050919050565b6000613d6e601d836142d0565b9150613d79826147e2565b602082019050919050565b6000613d916006836142d0565b9150613d9c8261480b565b602082019050919050565b6000613db4602a836142d0565b9150613dbf82614834565b604082019050919050565b6000613dd7601a836142d0565b9150613de282614883565b602082019050919050565b613df681614449565b82525050565b613e0581614453565b82525050565b6000613e178284613b2e565b915081905092915050565b6000613e2e8284613b5f565b915081905092915050565b6000613e4482613c49565b9150613e508285613b17565b602082019150613e608284613b17565b6020820191508190509392505050565b6000602082019050613e856000830184613aea565b92915050565b6000604082019050613ea06000830185613aea565b613ead6020830184613aea565b9392505050565b6000604082019050613ec96000830185613aea565b613ed66020830184613ded565b9392505050565b6000606082019050613ef26000830186613aea565b613eff6020830185613ded565b613f0c6040830184613aea565b949350505050565b6000602082019050613f296000830184613af9565b92915050565b6000602082019050613f446000830184613b08565b92915050565b600060c082019050613f5f6000830189613b08565b613f6c6020830188613aea565b613f796040830187613aea565b613f866060830186613ded565b613f936080830185613ded565b613fa060a0830184613ded565b979650505050505050565b6000608082019050613fc06000830187613b08565b613fcd6020830186613b08565b613fda6040830185613bde565b613fe76060830184613aea565b95945050505050565b60006080820190506140056000830187613b08565b6140126020830186613dfc565b61401f6040830185613b08565b61402c6060830184613b08565b95945050505050565b6000602082019050818103600083015261404f8184613bed565b905092915050565b6000602082019050818103600083015261407081613c26565b9050919050565b6000602082019050818103600083015261409081613c6c565b9050919050565b600060208201905081810360008301526140b081613c8f565b9050919050565b600060208201905081810360008301526140d081613cb2565b9050919050565b600060208201905081810360008301526140f081613cd5565b9050919050565b6000602082019050818103600083015261411081613cf8565b9050919050565b6000602082019050818103600083015261413081613d1b565b9050919050565b6000602082019050818103600083015261415081613d3e565b9050919050565b6000602082019050818103600083015261417081613d61565b9050919050565b6000602082019050818103600083015261419081613d84565b9050919050565b600060208201905081810360008301526141b081613da7565b9050919050565b600060208201905081810360008301526141d081613dca565b9050919050565b60006020820190506141ec6000830184613ded565b92915050565b60006060820190506142076000830186613ded565b6142146020830185613ded565b6142216040830184613ded565b949350505050565b600060208201905061423e6000830184613dfc565b92915050565b600061424e61425f565b905061425a82826144e6565b919050565b6000604051905090565b600067ffffffffffffffff821115614284576142836145f7565b5b61428d8261463a565b9050602081019050919050565b60008190508160005260206000209050919050565b600081519050919050565b600081519050919050565b600081905092915050565b600082825260208201905092915050565b600081905092915050565b60006142f782614449565b915061430283614449565b9250827fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff038211156143375761433661456a565b5b828201905092915050565b600061434d82614449565b915061435883614449565b92508261436857614367614599565b5b828204905092915050565b600061437e82614449565b915061438983614449565b9250817fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff04831182151516156143c2576143c161456a565b5b828202905092915050565b60006143d882614449565b91506143e383614449565b9250828210156143f6576143f561456a565b5b828203905092915050565b600061440c82614429565b9050919050565b60008115159050919050565b6000819050919050565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b6000819050919050565b600060ff82169050919050565b600061446b82614453565b9050919050565b82818337600083830152505050565b60005b8381101561449f578082015181840152602081019050614484565b838111156144ae576000848401525b50505050565b600060028204905060018216806144cc57607f821691505b602082108114156144e0576144df6145c8565b5b50919050565b6144ef8261463a565b810181811067ffffffffffffffff8211171561450e5761450d6145f7565b5b80604052505050565b600061452282614449565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8214156145555761455461456a565b5b600182019050919050565b6000819050919050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052602260045260246000fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b600080fd5b600080fd5b600080fd5b600080fd5b6000601f19601f8301169050919050565b7f59414d2f696e76616c69642d616464726573732d300000000000000000000000600082015250565b7f1901000000000000000000000000000000000000000000000000000000000000600082015250565b7f536166654d6174683a206164646974696f6e206f766572666c6f770000000000600082015250565b7f59414d2f696e76616c69642d7065726d69740000000000000000000000000000600082015250565b7f616c726561647920696e697469616c697a656400000000000000000000000000600082015250565b7f59414d2f7065726d69742d657870697265640000000000000000000000000000600082015250565b7f536166654d6174683a206d756c7469706c69636174696f6e206f766572666c6f60008201527f7700000000000000000000000000000000000000000000000000000000000000602082015250565b7f2170656e64696e67000000000000000000000000000000000000000000000000600082015250565b7f6e6f74206d696e74657200000000000000000000000000000000000000000000600082015250565b7f416464726573733a2063616c6c20746f206e6f6e2d636f6e7472616374000000600082015250565b7f66726f7a656e0000000000000000000000000000000000000000000000000000600082015250565b7f5361666545524332303a204552433230206f7065726174696f6e20646964206e60008201527f6f74207375636365656400000000000000000000000000000000000000000000602082015250565b7f6d6178207363616c696e6720666163746f7220746f6f206c6f77000000000000600082015250565b6148b581614401565b81146148c057600080fd5b50565b6148cc81614413565b81146148d757600080fd5b50565b6148e38161441f565b81146148ee57600080fd5b50565b6148fa81614449565b811461490557600080fd5b50565b61491181614453565b811461491c57600080fd5b5056fea264697066735822122069a519298fdd4ff869c0788f64373c39740e9f15d6aa8f716094f93806f75c7664736f6c63430008070033",
}

// MLSABI is the input ABI used to generate the binding from.
// Deprecated: Use MLSMetaData.ABI instead.
var MLSABI = MLSMetaData.ABI

// MLSBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use MLSMetaData.Bin instead.
var MLSBin = MLSMetaData.Bin

// DeployMLS deploys a new Ethereum contract, binding an instance of MLS to it.
func DeployMLS(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *MLS, error) {
	parsed, err := MLSMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(MLSBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &MLS{MLSCaller: MLSCaller{contract: contract}, MLSTransactor: MLSTransactor{contract: contract}, MLSFilterer: MLSFilterer{contract: contract}}, nil
}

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
