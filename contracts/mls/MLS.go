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
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"BurnIsPaused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MintIsPaused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"RebaseIsPaused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TransferIsPaused\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"DefaultAdminDelayChangeCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"effectSchedule\",\"type\":\"uint48\"}],\"name\":\"DefaultAdminDelayChangeScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"DefaultAdminTransferCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"acceptSchedule\",\"type\":\"uint48\"}],\"name\":\"DefaultAdminTransferScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"epoch\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentSupply\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newSupply\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rebaseInterval\",\"type\":\"uint256\"}],\"name\":\"Rebase\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"BURNER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"CLOCK_MODE\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"FEE_RECIPIENT_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"GOVERNER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MANAGER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MINTER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PAUSER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"REBASER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"timepoint\",\"type\":\"uint256\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"who\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"balancePerShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"balanceToShareDecimals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"name\":\"balanceToShares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"}],\"name\":\"beginDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"refundee\",\"type\":\"address\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"burnPaused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cancelDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"}],\"name\":\"changeDefaultAdminDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"clock\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdminDelay\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdminDelayIncreaseWait\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"delegate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"delegates\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"timepoint\",\"type\":\"uint256\"}],\"name\":\"getPastTotalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"timepoint\",\"type\":\"uint256\"}],\"name\":\"getPastVotes\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"getVotes\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"timepoint\",\"type\":\"uint256\"}],\"name\":\"getVotes\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name_\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol_\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"decimals_\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"gov_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"initialSupply_\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"burner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"minter\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"rebaser\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"mintPaused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"status\",\"type\":\"bool\"}],\"name\":\"pauseBurn\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"status\",\"type\":\"bool\"}],\"name\":\"pauseMint\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"status\",\"type\":\"bool\"}],\"name\":\"pauseRebase\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"status\",\"type\":\"bool\"}],\"name\":\"pauseTransfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingDefaultAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingDefaultAdminDelay\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"},{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"preSyncSupply\",\"outputs\":[{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rebasePaused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"rescueTokens\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rewardsToSync\",\"outputs\":[{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollbackDefaultAdminDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"shareDecimals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"who\",\"type\":\"address\"}],\"name\":\"sharesOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"sharesToBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"syncEnd\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"syncStart\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"epoch\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"newSupply\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"syncInterval\",\"type\":\"uint256\"}],\"name\":\"syncSupply\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalShares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"timepoint\",\"type\":\"uint256\"}],\"name\":\"totalSupplyAt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupplyRaw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"transferPaused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x608060405234801562000010575f80fd5b506200001b62000021565b620000df565b5f54610100900460ff16156200008d5760405162461bcd60e51b815260206004820152602760248201527f496e697469616c697a61626c653a20636f6e747261637420697320696e697469604482015266616c697a696e6760c81b606482015260840160405180910390fd5b5f5460ff90811614620000dd575f805460ff191660ff9081179091556040519081527f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb38474024989060200160405180910390a15b565b61333280620000ed5f395ff3fe608060405234801561000f575f80fd5b50600436106103f5575f3560e01c806384ef8ffc11610216578063cf6eefb71161012a578063e63ab1e9116100b4578063f30e6e7711610084578063f30e6e771461096d578063f3ab777b14610980578063f5eb42dc14610993578063fb2cb34e146109a6578063fcd3533c146109b8575f80fd5b8063e63ab1e91461090b578063e82748ca1461091f578063eb9019d4146103f9578063ec87621c14610946575f80fd5b8063d684534e116100fa578063d684534e14610872578063d8ddf18f14610886578063da04d2e014610899578063dd62ed3e146108c0578063e34fed82146108f8575f80fd5b8063cf6eefb714610815578063d539139314610843578063d547741f14610857578063d602b9fd1461086a575f80fd5b8063981b24d0116101ab578063a781a3fd1161017b578063a781a3fd146107d7578063a9059cbb146107df578063cc8463c8146107f2578063cea9d26f146107fa578063cefc14291461080d575f80fd5b8063981b24d0146107835780639ab24eb014610796578063a1eda53c146107a9578063a217fddf146107d0575f80fd5b806391d14854116101e657806391d148541461075a57806391ddadf41461076d57806394086eca1461077357806395d89b411461077b575f80fd5b806384ef8ffc1461071b5780638da5cb5b1461072c5780638e539e8c146107345780638f490d7014610747575f80fd5b806335191a9d1161030d57806353ca9f24116102a2578063649a5ec711610272578063649a5ec7146106b457806370a08231146106c75780637478c9e0146106da5780637e4831d3146106f457806383eb70e514610707575f80fd5b806353ca9f2414610653578063587cde1e146106675780635c19a95c14610690578063634e93da146106a1575f80fd5b80633af8e5eb116102dd5780633af8e5eb146105f257806340c10f19146106035780634bf5d7e91461061657806353735f3714610640575f80fd5b806335191a9d146105ba57806336568abe146105c45780633a46b1a8146105d75780633a98ef39146105ea575f80fd5b806318160ddd1161038e578063248a9ca31161035e578063248a9ca31461050d578063282c51f31461052f5780632f2ff15d14610556578063313ce567146105695780633141b2d714610588575f80fd5b806318160ddd146104cc5780631be8db96146104d45780631ecc17c4146104e757806323b872dd146104fa575f80fd5b806307655464116103c95780630765546414610473578063095ea7b3146104985780630aa6220b146104ab5780630b80d4f3146104b5575f80fd5b8062fdd58e146103f957806301ffc9a71461041f578063022d63fb1461044257806306fdde031461045e575b5f80fd5b61040c610407366004612bcd565b6109cb565b6040519081526020015b60405180910390f35b61043261042d366004612bf5565b6109df565b6040519015158152602001610416565b620697805b60405165ffffffffffff9091168152602001610416565b610466610a03565b6040516104169190612c3e565b60cd546104839063ffffffff1681565b60405163ffffffff9091168152602001610416565b6104326104a6366004612bcd565b610a8f565b6104b3610afa565b005b60cd5461048390600160201b900463ffffffff1681565b61040c610b0c565b6104326104e2366004612c7d565b610b1a565b6104326104f5366004612c7d565b610b54565b610432610508366004612c98565b610b8b565b61040c61051b366004612cd1565b5f9081526065602052604090206001015490565b61040c7f3c11d16cbaffd01df69ce1c404f6340ee057498f5f00246190ea54220576a84881565b6104b3610564366004612ce8565b610c20565b60cb546105769060ff1681565b60405160ff9091168152602001610416565b60cd546105a290600160401b90046001600160601b031681565b6040516001600160601b039091168152602001610416565b61040c620f424081565b6104b36105d2366004612ce8565b610c9f565b61040c6105e5366004612bcd565b610d88565b61040c610e10565b61040c69d3c21bcecceda100000081565b610432610611366004612bcd565b610e19565b60408051808201909152600e81526d06d6f64653d74696d657374616d760941b6020820152610466565b61040c61064e366004612cd1565b610e75565b60cb5461043290600160201b900460ff1681565b610678610675366004612d12565b90565b6040516001600160a01b039091168152602001610416565b6104b361069e366004612d12565b50565b6104b36106af366004612d12565b610e7f565b6104b36106c2366004612d2b565b610e92565b61040c6106d5366004612d12565b610ea5565b60cd546105a290600160a01b90046001600160601b031681565b60cb546104329062010000900460ff1681565b61040c5f805160206132dd83398151915281565b6098546001600160a01b0316610678565b610678610eaf565b61040c610742366004612cd1565b610ec2565b610432610755366004612d50565b610f34565b610432610768366004612ce8565b61113b565b42610447565b61040c611165565b61046661116e565b61040c610791366004612cd1565b61117b565b61040c6107a4366004612d12565b611185565b6107b16111a5565b6040805165ffffffffffff938416815292909116602083015201610416565b61040c5f81565b61040c6111f7565b6104326107ed366004612bcd565b61120b565b61044761124e565b610432610808366004612c98565b6112ac565b6104b3611333565b61081d6113b0565b604080516001600160a01b03909316835265ffffffffffff909116602083015201610416565b61040c5f805160206132bd83398151915281565b6104b3610865366004612ce8565b6113d1565b6104b361144e565b60cb54610432906301000000900460ff1681565b61040c610894366004612cd1565b611460565b61040c7f704c992d358ec8f6051d88e5bd9f92457afedcbc3e2d110fcd019b5eda48e52e81565b61040c6108ce366004612d79565b6001600160a01b039182165f90815260cc6020908152604080832093909416825291909152205490565b6104b3610906366004612e3e565b61146a565b61040c5f8051602061329d83398151915281565b61040c7fb6edeab710812f8917b946c63c63b900f456e6a1abea66a90b1f8277f035664b81565b61040c7f241ecf16d79d0f8dbfb92cbc07fe17840425976cf0667f022fe9877caa831b0881565b61043261097b366004612c7d565b6116ee565b61043261098e366004612c7d565b611727565b61040c6109a1366004612d12565b611763565b60cb5461043290610100900460ff1681565b6104326109c6366004612ce8565b61176d565b5f6109d68383610d88565b90505b92915050565b5f6001600160e01b031982166318a4c3c360e11b14806109d957506109d9826117d2565b60c98054610a1090612eff565b80601f0160208091040260200160405190810160405280929190818152602001828054610a3c90612eff565b8015610a875780601f10610a5e57610100808354040283529160200191610a87565b820191905f5260205f20905b815481529060010190602001808311610a6a57829003601f168201915b505050505081565b335f81815260cc602090815260408083206001600160a01b038716808552925280832085905551919290917f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b92590610ae99086815260200190565b60405180910390a350600192915050565b5f610b0481611806565b61069e611810565b5f610b1561181c565b905090565b5f5f8051602061329d833981519152610b3281611806565b60cb805463ff0000001916630100000085151502179055600191505b50919050565b5f5f8051602061329d833981519152610b6c81611806565b60cb80548415156101000261ff00199091161790556001915050919050565b60cb545f90610100900460ff161515600103610bba57604051630a31f55760e31b815260040160405180910390fd5b6001600160a01b0384165f90815260cc60209081526040808320338452909152902054610be8908390612f45565b6001600160a01b0385165f90815260cc60209081526040808320338452909152902055610c16848484611833565b5060019392505050565b81610c915760405162461bcd60e51b815260206004820152603660248201527f416363657373436f6e74726f6c3a2063616e2774206469726563746c79206772604482015275616e742064656661756c742061646d696e20726f6c6560501b60648201526084015b60405180910390fd5b610c9b828261195d565b5050565b81158015610cba57506098546001600160a01b038281169116145b15610d7e575f80610cc96113b0565b90925090506001600160a01b038216158015610cec575065ffffffffffff811615155b8015610cff57504265ffffffffffff8216105b610d695760405162461bcd60e51b815260206004820152603560248201527f416363657373436f6e74726f6c3a206f6e6c792063616e2072656e6f756e636560448201527420696e2074776f2064656c6179656420737465707360581b6064820152608401610c88565b50506097805465ffffffffffff60a01b191690555b610c9b8282611986565b5f4265ffffffffffff168210610dd75760405162461bcd60e51b81526020600482015260146024820152730566f7465733a20667574757265206c6f6f6b75760641b6044820152606401610c88565b610e00610de383611a00565b6001600160a01b0385165f90815260fb6020526040902090611a68565b6001600160e01b03169392505050565b5f610b15611b16565b5f5f805160206132bd833981519152610e3181611806565b60cb5462010000900460ff161515600103610e5f57604051632c7e18c160e11b815260040160405180910390fd5b610e698484611b2f565b600191505b5092915050565b5f6109d982611b81565b5f610e8981611806565b610c9b82611bcc565b5f610e9c81611806565b610c9b82611c3e565b5f6109d982611ca6565b5f610b156098546001600160a01b031690565b5f4265ffffffffffff168210610f115760405162461bcd60e51b81526020600482015260146024820152730566f7465733a20667574757265206c6f6f6b75760641b6044820152606401610c88565b610f25610f1d83611a00565b60fc90611a68565b6001600160e01b031692915050565b5f5f805160206132dd833981519152610f4c81611806565b60cb54600160201b900460ff161515600103610f7b57604051631a4a812960e21b815260040160405180910390fd5b5f610f8461181c565b90508085101561101a57610f9785611cb8565b60cd805467ffffffffffffffff16600160401b6001600160601b0393909316929092026001600160a01b0316919091179055610fd242611a00565b60cd60046101000a81548163ffffffff021916908363ffffffff160217905550610ffb42611a00565b60cd805463ffffffff191663ffffffff929092169190911790556110e7565b61102381611cb8565b60cd80546001600160601b0392909216600160401b0273ffffffffffffffffffffffff00000000000000001990921691909117905561106a6110658287612f45565b611cb8565b60cd80546001600160601b0392909216600160a01b026001600160a01b039092169190911790556110a361109e8542612f58565b611a00565b60cd60046101000a81548163ffffffff021916908363ffffffff1602179055506110cc42611a00565b60cd805463ffffffff191663ffffffff929092169190911790555b6040805187815260208101839052908101869052606081018590527f73fc076a6dc311c86aa8be0baa48f246eeb171cb2728ea07541508e63767d9de9060800160405180910390a150600195945050505050565b5f9182526065602090815260408084206001600160a01b0393909316845291905290205460ff1690565b5f610b15611d1f565b60ca8054610a1090612eff565b5f6109d982610ec2565b6001600160a01b0381165f90815260fb60205260408120610f2590611d5f565b6098545f90600160d01b900465ffffffffffff1680151580156111d057504265ffffffffffff821610155b6111db575f806111ef565b609854600160a01b900465ffffffffffff16815b915091509091565b5f610b1569d3c21bcecceda1000000611b81565b60cb545f90610100900460ff16151560010361123a57604051630a31f55760e31b815260040160405180910390fd5b611245338484611833565b50600192915050565b6098545f90600160d01b900465ffffffffffff16801515801561127857504265ffffffffffff8216105b61129357609754600160d01b900465ffffffffffff166112a6565b609854600160a01b900465ffffffffffff165b91505090565b5f806112b781611806565b60405163a9059cbb60e01b81526001600160a01b0385811660048301526024820185905286169063a9059cbb906044016020604051808303815f875af1158015611303573d5f803e3d5ffd5b505050506040513d601f19601f820116820180604052508101906113279190612f6b565b50600195945050505050565b5f61133c6113b0565b509050336001600160a01b038216146113a85760405162461bcd60e51b815260206004820152602860248201527f416363657373436f6e74726f6c3a2070656e64696e672061646d696e206d75736044820152671d081858d8d95c1d60c21b6064820152608401610c88565b61069e611d96565b6097546001600160a01b03811691600160a01b90910465ffffffffffff1690565b816114445760405162461bcd60e51b815260206004820152603760248201527f416363657373436f6e74726f6c3a2063616e2774206469726563746c7920726560448201527f766f6b652064656661756c742061646d696e20726f6c650000000000000000006064820152608401610c88565b610c9b8282611e5e565b5f61145881611806565b61069e611e82565b5f6109d982611e8c565b5f54610100900460ff161580801561148857505f54600160ff909116105b806114a15750303b1580156114a157505f5460ff166001145b6115045760405162461bcd60e51b815260206004820152602e60248201527f496e697469616c697a61626c653a20636f6e747261637420697320616c72656160448201526d191e481a5b9a5d1a585b1a5e995960921b6064820152608401610c88565b5f805460ff191660011790558015611525575f805461ff0019166101001790555b60c96115318a82612fd3565b5060ca61153e8982612fd3565b5060cb805460ff191660ff891617905561155785611cb8565b60cd805467ffffffffffffffff16600160401b6001600160601b0393909316929092026001600160a01b031691909117905561159242611a00565b60cd60046101000a81548163ffffffff021916908363ffffffff1602179055506115bb42611a00565b60cd805463ffffffff191663ffffffff929092169190911790556115e05f8787611833565b6115ea5f87611ec3565b6116015f805160206132dd83398151915287611ef3565b6116185f805160206132bd83398151915287611ef3565b61162f5f8051602061329d83398151915287611ef3565b6116597f3c11d16cbaffd01df69ce1c404f6340ee057498f5f00246190ea54220576a84885611ef3565b6116705f805160206132bd83398151915284611ef3565b6116875f805160206132bd83398151915283611ef3565b61169e5f805160206132dd83398151915283611ef3565b80156116e3575f805461ff0019169055604051600181527f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb38474024989060200160405180910390a15b505050505050505050565b5f5f8051602061329d83398151915261170681611806565b60cb8054841515620100000262ff0000199091161790556001915050919050565b5f5f8051602061329d83398151915261173f81611806565b60cb8054841515600160201b0264ff00000000199091161790556001915050919050565b5f6109d982611185565b60cb545f906301000000900460ff16151560010361179e576040516302f85e9b60e21b815260040160405180910390fd5b7f3c11d16cbaffd01df69ce1c404f6340ee057498f5f00246190ea54220576a8486117c881611806565b610e698484611f9c565b5f6001600160e01b03198216637965db0b60e01b14806109d957506301ffc9a760e01b6001600160e01b03198316146109d9565b61069e8133611fa7565b61181a5f80612000565b565b5f620f4240611829611d1f565b610b1591906130a3565b5f61183d82611e8c565b90506001600160a01b0384166118a15761185682611cb8565b60cd8054600890611878908490600160401b90046001600160601b03166130c2565b92506101000a8154816001600160601b0302191690836001600160601b031602179055506118ff565b6001600160a01b0383166118ff576118b882611cb8565b60cd80546008906118da908490600160401b90046001600160601b03166130e2565b92506101000a8154816001600160601b0302191690836001600160601b031602179055505b61190a8484836120bf565b826001600160a01b0316846001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef8460405161194f91815260200190565b60405180910390a350505050565b5f8281526065602052604090206001015461197781611806565b6119818383611ef3565b505050565b6001600160a01b03811633146119f65760405162461bcd60e51b815260206004820152602f60248201527f416363657373436f6e74726f6c3a2063616e206f6e6c792072656e6f756e636560448201526e103937b632b9903337b91039b2b63360891b6064820152608401610c88565b610c9b8282612113565b5f63ffffffff821115611a645760405162461bcd60e51b815260206004820152602660248201527f53616665436173743a2076616c756520646f65736e27742066697420696e203360448201526532206269747360d01b6064820152608401610c88565b5090565b81545f9081816005811115611ac2575f611a818461214e565b611a8b9085612f45565b5f8881526020902090915081015463ffffffff9081169087161015611ab257809150611ac0565b611abd816001612f58565b92505b505b5f611acf87878585612232565b90508015611b0957611af387611ae6600184612f45565b5f91825260209091200190565b54600160201b90046001600160e01b0316611b0b565b5f5b979650505050505050565b5f611b2160fc611d5f565b6001600160e01b0316905090565b611b3a5f8383611833565b604080516001600160a01b0384168152602081018390527f0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d412139688591015b60405180910390a15050565b5f80611b8b611b16565b90508015611bb857611bb3611b9e611d1f565b611bab620f424084613102565b85919061228d565b611bc5565b611bc5620f4240846130a3565b9392505050565b5f611bd561124e565b611bde426122a8565b611be89190613119565b9050611bf4828261230e565b60405165ffffffffffff821681526001600160a01b038316907f3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed69060200160405180910390a25050565b5f611c488261238b565b611c51426122a8565b611c5b9190613119565b9050611c678282612000565b6040805165ffffffffffff8085168252831660208201527ff1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b9101611b75565b5f6109d9611cb383611185565b611b81565b5f6001600160601b03821115611a645760405162461bcd60e51b815260206004820152602660248201527f53616665436173743a2076616c756520646f65736e27742066697420696e203960448201526536206269747360d01b6064820152608401610c88565b5f805f80611d2b6123cd565b91945092509050611d4082620f42408361228d565b611d4d620f424085613102565b611d579190612f58565b935050505090565b80545f908015611d8e57611d7883611ae6600184612f45565b54600160201b90046001600160e01b0316611bc5565b5f9392505050565b5f80611da06113b0565b91509150611db58165ffffffffffff16151590565b8015611dc857504265ffffffffffff8216105b611e255760405162461bcd60e51b815260206004820152602860248201527f416363657373436f6e74726f6c3a207472616e736665722064656c6179206e6f6044820152671d081c185cdcd95960c21b6064820152608401610c88565b611e405f611e3b6098546001600160a01b031690565b612113565b611e4a5f83611ef3565b5050609780546001600160d01b0319169055565b5f82815260656020526040902060010154611e7881611806565b6119818383612113565b61181a5f8061230e565b5f80611e96611b16565b90508015611eb657611bb3611eae620f424083613102565b611bab611d1f565b611bc5620f424084613102565b5f54610100900460ff16611ee95760405162461bcd60e51b8152600401610c8890613138565b610c9b82826124b2565b81611f92575f611f0b6098546001600160a01b031690565b6001600160a01b031614611f765760405162461bcd60e51b815260206004820152602c60248201527f416363657373436f6e74726f6c3a2064656661756c742061646d696e20616c7260448201526b1958591e4819dc985b9d195960a21b6064820152608401610c88565b609880546001600160a01b0319166001600160a01b0383161790555b610c9b8282612557565b610c9b815f84611833565b611fb1828261113b565b610c9b57611fbe816125dc565b611fc98360206125ee565b604051602001611fda929190613183565b60408051601f198184030181529082905262461bcd60e51b8252610c8891600401612c3e565b609854600160d01b900465ffffffffffff168015612082574265ffffffffffff8216101561205957609854609780546001600160d01b0316600160a01b90920465ffffffffffff16600160d01b02919091179055612082565b6040517f2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5905f90a15b50609880546001600160a01b0316600160a01b65ffffffffffff948516026001600160d01b031617600160d01b9290931691909102919091179055565b6001600160a01b0383166120e6576120e360fc6127846120de8461278f565b6127f7565b50505b6001600160a01b0382166121085761210560fc6128386120de8461278f565b50505b611981838383612843565b8115801561212e57506098546001600160a01b038281169116145b1561214457609880546001600160a01b03191690555b610c9b82826128e7565b5f815f0361215d57505f919050565b5f60016121698461294d565b901c6001901b905060018184816121825761218261308f565b048201901c9050600181848161219a5761219a61308f565b048201901c905060018184816121b2576121b261308f565b048201901c905060018184816121ca576121ca61308f565b048201901c905060018184816121e2576121e261308f565b048201901c905060018184816121fa576121fa61308f565b048201901c905060018184816122125761221261308f565b048201901c9050611bc58182858161222c5761222c61308f565b046129e0565b5f5b81831015612285575f61224784846129f5565b5f8781526020902090915063ffffffff86169082015463ffffffff1611156122715780925061227f565b61227c816001612f58565b93505b50612234565b509392505050565b5f825f1904841183021582026122a1575f80fd5b5091020490565b5f65ffffffffffff821115611a645760405162461bcd60e51b815260206004820152602660248201527f53616665436173743a2076616c756520646f65736e27742066697420696e203460448201526538206269747360d01b6064820152608401610c88565b5f6123176113b0565b6097805465ffffffffffff8616600160a01b026001600160d01b03199091166001600160a01b03881617179055915061235990508165ffffffffffff16151590565b15611981576040517f8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109905f90a1505050565b5f8061239561124e565b90508065ffffffffffff168365ffffffffffff16116123b857611bb383826131f7565b611bc565ffffffffffff8416620697806129e0565b5f805f806123da42611a00565b60cd5490915063ffffffff600160201b8204811691818116916001600160601b03600160401b8304811692600160a01b9004169085168411612431576001600160601b039182169891169650600195509350505050565b8263ffffffff168563ffffffff160361245d57506001600160601b0316965f9650600195509350505050565b5f6124688487613216565b6124819063ffffffff166001600160601b038416613102565b90505f61248e8587613216565b6001600160601b039094169a9199505063ffffffff92909216965090945050505050565b5f54610100900460ff166124d85760405162461bcd60e51b8152600401610c8890613138565b6001600160a01b03811661252e5760405162461bcd60e51b815260206004820152601e60248201527f416363657373436f6e74726f6c3a20302064656661756c742061646d696e00006044820152606401610c88565b609780546001600160d01b0316600160d01b65ffffffffffff851602179055610c9b5f82611ef3565b612561828261113b565b610c9b575f8281526065602090815260408083206001600160a01b03851684529091529020805460ff191660011790556125983390565b6001600160a01b0316816001600160a01b0316837f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45050565b60606109d96001600160a01b03831660145b60605f6125fc836002613102565b612607906002612f58565b67ffffffffffffffff81111561261f5761261f612da1565b6040519080825280601f01601f191660200182016040528015612649576020820181803683370190505b509050600360fc1b815f8151811061266357612663613233565b60200101906001600160f81b03191690815f1a905350600f60fb1b8160018151811061269157612691613233565b60200101906001600160f81b03191690815f1a9053505f6126b3846002613102565b6126be906001612f58565b90505b6001811115612735576f181899199a1a9b1b9c1cb0b131b232b360811b85600f16601081106126f2576126f2613233565b1a60f81b82828151811061270857612708613233565b60200101906001600160f81b03191690815f1a90535060049490941c9361272e81613247565b90506126c1565b5083156109d65760405162461bcd60e51b815260206004820181905260248201527f537472696e67733a20686578206c656e67746820696e73756666696369656e746044820152606401610c88565b5f6109d6828461325c565b5f6001600160e01b03821115611a645760405162461bcd60e51b815260206004820152602760248201527f53616665436173743a2076616c756520646f65736e27742066697420696e20326044820152663234206269747360c81b6064820152608401610c88565b5f8061282b61280d4265ffffffffffff16611a00565b61282361281988611d5f565b868863ffffffff16565b879190612a0f565b915091505b935093915050565b5f6109d6828461327c565b816001600160a01b0316836001600160a01b03161415801561286457505f81115b15611981576001600160a01b038316156128a6576001600160a01b0383165f90815260fb6020526040812081906128a1906128386120de8661278f565b505050505b6001600160a01b03821615611981576001600160a01b0382165f90815260fb6020526040812081906128de906127846120de8661278f565b50505050505050565b6128f1828261113b565b15610c9b575f8281526065602090815260408083206001600160a01b0385168085529252808320805460ff1916905551339285917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a45050565b5f80608083901c1561296157608092831c92015b604083901c1561297357604092831c92015b602083901c1561298557602092831c92015b601083901c1561299757601092831c92015b600883901c156129a957600892831c92015b600483901c156129bb57600492831c92015b600283901c156129cd57600292831c92015b600183901c156109d95760010192915050565b5f8183106129ee57816109d6565b5090919050565b5f612a0360028484186130a3565b6109d690848416612f58565b5f8061282b85858582545f9081908015612b5a575f612a3387611ae6600185612f45565b60408051808201909152905463ffffffff808216808452600160201b9092046001600160e01b031660208401529192509087161015612ab45760405162461bcd60e51b815260206004820152601b60248201527f436865636b706f696e743a2064656372656173696e67206b65797300000000006044820152606401610c88565b805163ffffffff808816911603612afc5784612ad588611ae6600186612f45565b80546001600160e01b0392909216600160201b0263ffffffff909216919091179055612b4a565b6040805180820190915263ffffffff80881682526001600160e01b0380881660208085019182528b54600181018d555f8d81529190912094519151909216600160201b029216919091179101555b6020015192508391506128309050565b50506040805180820190915263ffffffff80851682526001600160e01b0380851660208085019182528854600181018a555f8a815291822095519251909316600160201b029190931617920191909155905081612830565b80356001600160a01b0381168114612bc8575f80fd5b919050565b5f8060408385031215612bde575f80fd5b612be783612bb2565b946020939093013593505050565b5f60208284031215612c05575f80fd5b81356001600160e01b0319811681146109d6575f80fd5b5f5b83811015612c36578181015183820152602001612c1e565b50505f910152565b602081525f8251806020840152612c5c816040850160208701612c1c565b601f01601f19169190910160400192915050565b801515811461069e575f80fd5b5f60208284031215612c8d575f80fd5b81356109d681612c70565b5f805f60608486031215612caa575f80fd5b612cb384612bb2565b9250612cc160208501612bb2565b9150604084013590509250925092565b5f60208284031215612ce1575f80fd5b5035919050565b5f8060408385031215612cf9575f80fd5b82359150612d0960208401612bb2565b90509250929050565b5f60208284031215612d22575f80fd5b6109d682612bb2565b5f60208284031215612d3b575f80fd5b813565ffffffffffff811681146109d6575f80fd5b5f805f60608486031215612d62575f80fd5b505081359360208301359350604090920135919050565b5f8060408385031215612d8a575f80fd5b612d9383612bb2565b9150612d0960208401612bb2565b634e487b7160e01b5f52604160045260245ffd5b5f82601f830112612dc4575f80fd5b813567ffffffffffffffff80821115612ddf57612ddf612da1565b604051601f8301601f19908116603f01168101908282118183101715612e0757612e07612da1565b81604052838152866020858801011115612e1f575f80fd5b836020870160208301375f602085830101528094505050505092915050565b5f805f805f805f80610100898b031215612e56575f80fd5b883567ffffffffffffffff80821115612e6d575f80fd5b612e798c838d01612db5565b995060208b0135915080821115612e8e575f80fd5b50612e9b8b828c01612db5565b975050604089013560ff81168114612eb1575f80fd5b9550612ebf60608a01612bb2565b945060808901359350612ed460a08a01612bb2565b9250612ee260c08a01612bb2565b9150612ef060e08a01612bb2565b90509295985092959890939650565b600181811c90821680612f1357607f821691505b602082108103610b4e57634e487b7160e01b5f52602260045260245ffd5b634e487b7160e01b5f52601160045260245ffd5b818103818111156109d9576109d9612f31565b808201808211156109d9576109d9612f31565b5f60208284031215612f7b575f80fd5b81516109d681612c70565b601f821115611981575f81815260208120601f850160051c81016020861015612fac5750805b601f850160051c820191505b81811015612fcb57828155600101612fb8565b505050505050565b815167ffffffffffffffff811115612fed57612fed612da1565b61300181612ffb8454612eff565b84612f86565b602080601f831160018114613034575f841561301d5750858301515b5f19600386901b1c1916600185901b178555612fcb565b5f85815260208120601f198616915b8281101561306257888601518255948401946001909101908401613043565b508582101561307f57878501515f19600388901b60f8161c191681555b5050505050600190811b01905550565b634e487b7160e01b5f52601260045260245ffd5b5f826130bd57634e487b7160e01b5f52601260045260245ffd5b500490565b6001600160601b03818116838216019080821115610e6e57610e6e612f31565b6001600160601b03828116828216039080821115610e6e57610e6e612f31565b80820281158282048414176109d9576109d9612f31565b65ffffffffffff818116838216019080821115610e6e57610e6e612f31565b6020808252602b908201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960408201526a6e697469616c697a696e6760a81b606082015260800190565b7f416363657373436f6e74726f6c3a206163636f756e742000000000000000000081525f83516131ba816017850160208801612c1c565b7001034b99036b4b9b9b4b733903937b6329607d1b60179184019182015283516131eb816028840160208801612c1c565b01602801949350505050565b65ffffffffffff828116828216039080821115610e6e57610e6e612f31565b63ffffffff828116828216039080821115610e6e57610e6e612f31565b634e487b7160e01b5f52603260045260245ffd5b5f8161325557613255612f31565b505f190190565b6001600160e01b03818116838216019080821115610e6e57610e6e612f31565b6001600160e01b03828116828216039080821115610e6e57610e6e612f3156fe65d7a28e3265b37a6474929f336521b332c1681b933f6cb9f3376673440d862a9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a65fde63b561377d1441afa201ff619faac2ff8fed70a7fbdbe7a5cb07768c0b75a26469706673582212208cc24531436a2d5f15a12a257b85aecee815da62db2ccb4808cc1ffb2b45a13564736f6c63430008140033",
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

// BURNERROLE is a free data retrieval call binding the contract method 0x282c51f3.
//
// Solidity: function BURNER_ROLE() view returns(bytes32)
func (_MLS *MLSCaller) BURNERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "BURNER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// BURNERROLE is a free data retrieval call binding the contract method 0x282c51f3.
//
// Solidity: function BURNER_ROLE() view returns(bytes32)
func (_MLS *MLSSession) BURNERROLE() ([32]byte, error) {
	return _MLS.Contract.BURNERROLE(&_MLS.CallOpts)
}

// BURNERROLE is a free data retrieval call binding the contract method 0x282c51f3.
//
// Solidity: function BURNER_ROLE() view returns(bytes32)
func (_MLS *MLSCallerSession) BURNERROLE() ([32]byte, error) {
	return _MLS.Contract.BURNERROLE(&_MLS.CallOpts)
}

// CLOCKMODE is a free data retrieval call binding the contract method 0x4bf5d7e9.
//
// Solidity: function CLOCK_MODE() pure returns(string)
func (_MLS *MLSCaller) CLOCKMODE(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "CLOCK_MODE")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// CLOCKMODE is a free data retrieval call binding the contract method 0x4bf5d7e9.
//
// Solidity: function CLOCK_MODE() pure returns(string)
func (_MLS *MLSSession) CLOCKMODE() (string, error) {
	return _MLS.Contract.CLOCKMODE(&_MLS.CallOpts)
}

// CLOCKMODE is a free data retrieval call binding the contract method 0x4bf5d7e9.
//
// Solidity: function CLOCK_MODE() pure returns(string)
func (_MLS *MLSCallerSession) CLOCKMODE() (string, error) {
	return _MLS.Contract.CLOCKMODE(&_MLS.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_MLS *MLSCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_MLS *MLSSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _MLS.Contract.DEFAULTADMINROLE(&_MLS.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_MLS *MLSCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _MLS.Contract.DEFAULTADMINROLE(&_MLS.CallOpts)
}

// FEERECIPIENTROLE is a free data retrieval call binding the contract method 0xe82748ca.
//
// Solidity: function FEE_RECIPIENT_ROLE() view returns(bytes32)
func (_MLS *MLSCaller) FEERECIPIENTROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "FEE_RECIPIENT_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// FEERECIPIENTROLE is a free data retrieval call binding the contract method 0xe82748ca.
//
// Solidity: function FEE_RECIPIENT_ROLE() view returns(bytes32)
func (_MLS *MLSSession) FEERECIPIENTROLE() ([32]byte, error) {
	return _MLS.Contract.FEERECIPIENTROLE(&_MLS.CallOpts)
}

// FEERECIPIENTROLE is a free data retrieval call binding the contract method 0xe82748ca.
//
// Solidity: function FEE_RECIPIENT_ROLE() view returns(bytes32)
func (_MLS *MLSCallerSession) FEERECIPIENTROLE() ([32]byte, error) {
	return _MLS.Contract.FEERECIPIENTROLE(&_MLS.CallOpts)
}

// GOVERNERROLE is a free data retrieval call binding the contract method 0xda04d2e0.
//
// Solidity: function GOVERNER_ROLE() view returns(bytes32)
func (_MLS *MLSCaller) GOVERNERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "GOVERNER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GOVERNERROLE is a free data retrieval call binding the contract method 0xda04d2e0.
//
// Solidity: function GOVERNER_ROLE() view returns(bytes32)
func (_MLS *MLSSession) GOVERNERROLE() ([32]byte, error) {
	return _MLS.Contract.GOVERNERROLE(&_MLS.CallOpts)
}

// GOVERNERROLE is a free data retrieval call binding the contract method 0xda04d2e0.
//
// Solidity: function GOVERNER_ROLE() view returns(bytes32)
func (_MLS *MLSCallerSession) GOVERNERROLE() ([32]byte, error) {
	return _MLS.Contract.GOVERNERROLE(&_MLS.CallOpts)
}

// MANAGERROLE is a free data retrieval call binding the contract method 0xec87621c.
//
// Solidity: function MANAGER_ROLE() view returns(bytes32)
func (_MLS *MLSCaller) MANAGERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "MANAGER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MANAGERROLE is a free data retrieval call binding the contract method 0xec87621c.
//
// Solidity: function MANAGER_ROLE() view returns(bytes32)
func (_MLS *MLSSession) MANAGERROLE() ([32]byte, error) {
	return _MLS.Contract.MANAGERROLE(&_MLS.CallOpts)
}

// MANAGERROLE is a free data retrieval call binding the contract method 0xec87621c.
//
// Solidity: function MANAGER_ROLE() view returns(bytes32)
func (_MLS *MLSCallerSession) MANAGERROLE() ([32]byte, error) {
	return _MLS.Contract.MANAGERROLE(&_MLS.CallOpts)
}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_MLS *MLSCaller) MINTERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "MINTER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_MLS *MLSSession) MINTERROLE() ([32]byte, error) {
	return _MLS.Contract.MINTERROLE(&_MLS.CallOpts)
}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_MLS *MLSCallerSession) MINTERROLE() ([32]byte, error) {
	return _MLS.Contract.MINTERROLE(&_MLS.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_MLS *MLSCaller) PAUSERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "PAUSER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_MLS *MLSSession) PAUSERROLE() ([32]byte, error) {
	return _MLS.Contract.PAUSERROLE(&_MLS.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_MLS *MLSCallerSession) PAUSERROLE() ([32]byte, error) {
	return _MLS.Contract.PAUSERROLE(&_MLS.CallOpts)
}

// REBASERROLE is a free data retrieval call binding the contract method 0x83eb70e5.
//
// Solidity: function REBASER_ROLE() view returns(bytes32)
func (_MLS *MLSCaller) REBASERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "REBASER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// REBASERROLE is a free data retrieval call binding the contract method 0x83eb70e5.
//
// Solidity: function REBASER_ROLE() view returns(bytes32)
func (_MLS *MLSSession) REBASERROLE() ([32]byte, error) {
	return _MLS.Contract.REBASERROLE(&_MLS.CallOpts)
}

// REBASERROLE is a free data retrieval call binding the contract method 0x83eb70e5.
//
// Solidity: function REBASER_ROLE() view returns(bytes32)
func (_MLS *MLSCallerSession) REBASERROLE() ([32]byte, error) {
	return _MLS.Contract.REBASERROLE(&_MLS.CallOpts)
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

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 timepoint) view returns(uint256)
func (_MLS *MLSCaller) BalanceOf(opts *bind.CallOpts, account common.Address, timepoint *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "balanceOf", account, timepoint)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 timepoint) view returns(uint256)
func (_MLS *MLSSession) BalanceOf(account common.Address, timepoint *big.Int) (*big.Int, error) {
	return _MLS.Contract.BalanceOf(&_MLS.CallOpts, account, timepoint)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 timepoint) view returns(uint256)
func (_MLS *MLSCallerSession) BalanceOf(account common.Address, timepoint *big.Int) (*big.Int, error) {
	return _MLS.Contract.BalanceOf(&_MLS.CallOpts, account, timepoint)
}

// BalanceOf0 is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address who) view returns(uint256)
func (_MLS *MLSCaller) BalanceOf0(opts *bind.CallOpts, who common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "balanceOf0", who)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf0 is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address who) view returns(uint256)
func (_MLS *MLSSession) BalanceOf0(who common.Address) (*big.Int, error) {
	return _MLS.Contract.BalanceOf0(&_MLS.CallOpts, who)
}

// BalanceOf0 is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address who) view returns(uint256)
func (_MLS *MLSCallerSession) BalanceOf0(who common.Address) (*big.Int, error) {
	return _MLS.Contract.BalanceOf0(&_MLS.CallOpts, who)
}

// BalancePerShare is a free data retrieval call binding the contract method 0xa781a3fd.
//
// Solidity: function balancePerShare() view returns(uint256)
func (_MLS *MLSCaller) BalancePerShare(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "balancePerShare")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalancePerShare is a free data retrieval call binding the contract method 0xa781a3fd.
//
// Solidity: function balancePerShare() view returns(uint256)
func (_MLS *MLSSession) BalancePerShare() (*big.Int, error) {
	return _MLS.Contract.BalancePerShare(&_MLS.CallOpts)
}

// BalancePerShare is a free data retrieval call binding the contract method 0xa781a3fd.
//
// Solidity: function balancePerShare() view returns(uint256)
func (_MLS *MLSCallerSession) BalancePerShare() (*big.Int, error) {
	return _MLS.Contract.BalancePerShare(&_MLS.CallOpts)
}

// BalanceToShareDecimals is a free data retrieval call binding the contract method 0x35191a9d.
//
// Solidity: function balanceToShareDecimals() view returns(uint256)
func (_MLS *MLSCaller) BalanceToShareDecimals(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "balanceToShareDecimals")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceToShareDecimals is a free data retrieval call binding the contract method 0x35191a9d.
//
// Solidity: function balanceToShareDecimals() view returns(uint256)
func (_MLS *MLSSession) BalanceToShareDecimals() (*big.Int, error) {
	return _MLS.Contract.BalanceToShareDecimals(&_MLS.CallOpts)
}

// BalanceToShareDecimals is a free data retrieval call binding the contract method 0x35191a9d.
//
// Solidity: function balanceToShareDecimals() view returns(uint256)
func (_MLS *MLSCallerSession) BalanceToShareDecimals() (*big.Int, error) {
	return _MLS.Contract.BalanceToShareDecimals(&_MLS.CallOpts)
}

// BalanceToShares is a free data retrieval call binding the contract method 0xd8ddf18f.
//
// Solidity: function balanceToShares(uint256 balance) view returns(uint256)
func (_MLS *MLSCaller) BalanceToShares(opts *bind.CallOpts, balance *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "balanceToShares", balance)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceToShares is a free data retrieval call binding the contract method 0xd8ddf18f.
//
// Solidity: function balanceToShares(uint256 balance) view returns(uint256)
func (_MLS *MLSSession) BalanceToShares(balance *big.Int) (*big.Int, error) {
	return _MLS.Contract.BalanceToShares(&_MLS.CallOpts, balance)
}

// BalanceToShares is a free data retrieval call binding the contract method 0xd8ddf18f.
//
// Solidity: function balanceToShares(uint256 balance) view returns(uint256)
func (_MLS *MLSCallerSession) BalanceToShares(balance *big.Int) (*big.Int, error) {
	return _MLS.Contract.BalanceToShares(&_MLS.CallOpts, balance)
}

// BurnPaused is a free data retrieval call binding the contract method 0xd684534e.
//
// Solidity: function burnPaused() view returns(bool)
func (_MLS *MLSCaller) BurnPaused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "burnPaused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// BurnPaused is a free data retrieval call binding the contract method 0xd684534e.
//
// Solidity: function burnPaused() view returns(bool)
func (_MLS *MLSSession) BurnPaused() (bool, error) {
	return _MLS.Contract.BurnPaused(&_MLS.CallOpts)
}

// BurnPaused is a free data retrieval call binding the contract method 0xd684534e.
//
// Solidity: function burnPaused() view returns(bool)
func (_MLS *MLSCallerSession) BurnPaused() (bool, error) {
	return _MLS.Contract.BurnPaused(&_MLS.CallOpts)
}

// Clock is a free data retrieval call binding the contract method 0x91ddadf4.
//
// Solidity: function clock() view returns(uint48)
func (_MLS *MLSCaller) Clock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "clock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Clock is a free data retrieval call binding the contract method 0x91ddadf4.
//
// Solidity: function clock() view returns(uint48)
func (_MLS *MLSSession) Clock() (*big.Int, error) {
	return _MLS.Contract.Clock(&_MLS.CallOpts)
}

// Clock is a free data retrieval call binding the contract method 0x91ddadf4.
//
// Solidity: function clock() view returns(uint48)
func (_MLS *MLSCallerSession) Clock() (*big.Int, error) {
	return _MLS.Contract.Clock(&_MLS.CallOpts)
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

// DefaultAdmin is a free data retrieval call binding the contract method 0x84ef8ffc.
//
// Solidity: function defaultAdmin() view returns(address)
func (_MLS *MLSCaller) DefaultAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "defaultAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DefaultAdmin is a free data retrieval call binding the contract method 0x84ef8ffc.
//
// Solidity: function defaultAdmin() view returns(address)
func (_MLS *MLSSession) DefaultAdmin() (common.Address, error) {
	return _MLS.Contract.DefaultAdmin(&_MLS.CallOpts)
}

// DefaultAdmin is a free data retrieval call binding the contract method 0x84ef8ffc.
//
// Solidity: function defaultAdmin() view returns(address)
func (_MLS *MLSCallerSession) DefaultAdmin() (common.Address, error) {
	return _MLS.Contract.DefaultAdmin(&_MLS.CallOpts)
}

// DefaultAdminDelay is a free data retrieval call binding the contract method 0xcc8463c8.
//
// Solidity: function defaultAdminDelay() view returns(uint48)
func (_MLS *MLSCaller) DefaultAdminDelay(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "defaultAdminDelay")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DefaultAdminDelay is a free data retrieval call binding the contract method 0xcc8463c8.
//
// Solidity: function defaultAdminDelay() view returns(uint48)
func (_MLS *MLSSession) DefaultAdminDelay() (*big.Int, error) {
	return _MLS.Contract.DefaultAdminDelay(&_MLS.CallOpts)
}

// DefaultAdminDelay is a free data retrieval call binding the contract method 0xcc8463c8.
//
// Solidity: function defaultAdminDelay() view returns(uint48)
func (_MLS *MLSCallerSession) DefaultAdminDelay() (*big.Int, error) {
	return _MLS.Contract.DefaultAdminDelay(&_MLS.CallOpts)
}

// DefaultAdminDelayIncreaseWait is a free data retrieval call binding the contract method 0x022d63fb.
//
// Solidity: function defaultAdminDelayIncreaseWait() view returns(uint48)
func (_MLS *MLSCaller) DefaultAdminDelayIncreaseWait(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "defaultAdminDelayIncreaseWait")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DefaultAdminDelayIncreaseWait is a free data retrieval call binding the contract method 0x022d63fb.
//
// Solidity: function defaultAdminDelayIncreaseWait() view returns(uint48)
func (_MLS *MLSSession) DefaultAdminDelayIncreaseWait() (*big.Int, error) {
	return _MLS.Contract.DefaultAdminDelayIncreaseWait(&_MLS.CallOpts)
}

// DefaultAdminDelayIncreaseWait is a free data retrieval call binding the contract method 0x022d63fb.
//
// Solidity: function defaultAdminDelayIncreaseWait() view returns(uint48)
func (_MLS *MLSCallerSession) DefaultAdminDelayIncreaseWait() (*big.Int, error) {
	return _MLS.Contract.DefaultAdminDelayIncreaseWait(&_MLS.CallOpts)
}

// Delegates is a free data retrieval call binding the contract method 0x587cde1e.
//
// Solidity: function delegates(address account) view returns(address)
func (_MLS *MLSCaller) Delegates(opts *bind.CallOpts, account common.Address) (common.Address, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "delegates", account)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Delegates is a free data retrieval call binding the contract method 0x587cde1e.
//
// Solidity: function delegates(address account) view returns(address)
func (_MLS *MLSSession) Delegates(account common.Address) (common.Address, error) {
	return _MLS.Contract.Delegates(&_MLS.CallOpts, account)
}

// Delegates is a free data retrieval call binding the contract method 0x587cde1e.
//
// Solidity: function delegates(address account) view returns(address)
func (_MLS *MLSCallerSession) Delegates(account common.Address) (common.Address, error) {
	return _MLS.Contract.Delegates(&_MLS.CallOpts, account)
}

// GetPastTotalSupply is a free data retrieval call binding the contract method 0x8e539e8c.
//
// Solidity: function getPastTotalSupply(uint256 timepoint) view returns(uint256)
func (_MLS *MLSCaller) GetPastTotalSupply(opts *bind.CallOpts, timepoint *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "getPastTotalSupply", timepoint)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPastTotalSupply is a free data retrieval call binding the contract method 0x8e539e8c.
//
// Solidity: function getPastTotalSupply(uint256 timepoint) view returns(uint256)
func (_MLS *MLSSession) GetPastTotalSupply(timepoint *big.Int) (*big.Int, error) {
	return _MLS.Contract.GetPastTotalSupply(&_MLS.CallOpts, timepoint)
}

// GetPastTotalSupply is a free data retrieval call binding the contract method 0x8e539e8c.
//
// Solidity: function getPastTotalSupply(uint256 timepoint) view returns(uint256)
func (_MLS *MLSCallerSession) GetPastTotalSupply(timepoint *big.Int) (*big.Int, error) {
	return _MLS.Contract.GetPastTotalSupply(&_MLS.CallOpts, timepoint)
}

// GetPastVotes is a free data retrieval call binding the contract method 0x3a46b1a8.
//
// Solidity: function getPastVotes(address account, uint256 timepoint) view returns(uint256)
func (_MLS *MLSCaller) GetPastVotes(opts *bind.CallOpts, account common.Address, timepoint *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "getPastVotes", account, timepoint)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPastVotes is a free data retrieval call binding the contract method 0x3a46b1a8.
//
// Solidity: function getPastVotes(address account, uint256 timepoint) view returns(uint256)
func (_MLS *MLSSession) GetPastVotes(account common.Address, timepoint *big.Int) (*big.Int, error) {
	return _MLS.Contract.GetPastVotes(&_MLS.CallOpts, account, timepoint)
}

// GetPastVotes is a free data retrieval call binding the contract method 0x3a46b1a8.
//
// Solidity: function getPastVotes(address account, uint256 timepoint) view returns(uint256)
func (_MLS *MLSCallerSession) GetPastVotes(account common.Address, timepoint *big.Int) (*big.Int, error) {
	return _MLS.Contract.GetPastVotes(&_MLS.CallOpts, account, timepoint)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_MLS *MLSCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_MLS *MLSSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _MLS.Contract.GetRoleAdmin(&_MLS.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_MLS *MLSCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _MLS.Contract.GetRoleAdmin(&_MLS.CallOpts, role)
}

// GetVotes is a free data retrieval call binding the contract method 0x9ab24eb0.
//
// Solidity: function getVotes(address account) view returns(uint256)
func (_MLS *MLSCaller) GetVotes(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "getVotes", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetVotes is a free data retrieval call binding the contract method 0x9ab24eb0.
//
// Solidity: function getVotes(address account) view returns(uint256)
func (_MLS *MLSSession) GetVotes(account common.Address) (*big.Int, error) {
	return _MLS.Contract.GetVotes(&_MLS.CallOpts, account)
}

// GetVotes is a free data retrieval call binding the contract method 0x9ab24eb0.
//
// Solidity: function getVotes(address account) view returns(uint256)
func (_MLS *MLSCallerSession) GetVotes(account common.Address) (*big.Int, error) {
	return _MLS.Contract.GetVotes(&_MLS.CallOpts, account)
}

// GetVotes0 is a free data retrieval call binding the contract method 0xeb9019d4.
//
// Solidity: function getVotes(address account, uint256 timepoint) view returns(uint256)
func (_MLS *MLSCaller) GetVotes0(opts *bind.CallOpts, account common.Address, timepoint *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "getVotes0", account, timepoint)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetVotes0 is a free data retrieval call binding the contract method 0xeb9019d4.
//
// Solidity: function getVotes(address account, uint256 timepoint) view returns(uint256)
func (_MLS *MLSSession) GetVotes0(account common.Address, timepoint *big.Int) (*big.Int, error) {
	return _MLS.Contract.GetVotes0(&_MLS.CallOpts, account, timepoint)
}

// GetVotes0 is a free data retrieval call binding the contract method 0xeb9019d4.
//
// Solidity: function getVotes(address account, uint256 timepoint) view returns(uint256)
func (_MLS *MLSCallerSession) GetVotes0(account common.Address, timepoint *big.Int) (*big.Int, error) {
	return _MLS.Contract.GetVotes0(&_MLS.CallOpts, account, timepoint)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_MLS *MLSCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_MLS *MLSSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _MLS.Contract.HasRole(&_MLS.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_MLS *MLSCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _MLS.Contract.HasRole(&_MLS.CallOpts, role, account)
}

// MintPaused is a free data retrieval call binding the contract method 0x7e4831d3.
//
// Solidity: function mintPaused() view returns(bool)
func (_MLS *MLSCaller) MintPaused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "mintPaused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// MintPaused is a free data retrieval call binding the contract method 0x7e4831d3.
//
// Solidity: function mintPaused() view returns(bool)
func (_MLS *MLSSession) MintPaused() (bool, error) {
	return _MLS.Contract.MintPaused(&_MLS.CallOpts)
}

// MintPaused is a free data retrieval call binding the contract method 0x7e4831d3.
//
// Solidity: function mintPaused() view returns(bool)
func (_MLS *MLSCallerSession) MintPaused() (bool, error) {
	return _MLS.Contract.MintPaused(&_MLS.CallOpts)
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

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MLS *MLSCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MLS *MLSSession) Owner() (common.Address, error) {
	return _MLS.Contract.Owner(&_MLS.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MLS *MLSCallerSession) Owner() (common.Address, error) {
	return _MLS.Contract.Owner(&_MLS.CallOpts)
}

// PendingDefaultAdmin is a free data retrieval call binding the contract method 0xcf6eefb7.
//
// Solidity: function pendingDefaultAdmin() view returns(address newAdmin, uint48 schedule)
func (_MLS *MLSCaller) PendingDefaultAdmin(opts *bind.CallOpts) (struct {
	NewAdmin common.Address
	Schedule *big.Int
}, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "pendingDefaultAdmin")

	outstruct := new(struct {
		NewAdmin common.Address
		Schedule *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.NewAdmin = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Schedule = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// PendingDefaultAdmin is a free data retrieval call binding the contract method 0xcf6eefb7.
//
// Solidity: function pendingDefaultAdmin() view returns(address newAdmin, uint48 schedule)
func (_MLS *MLSSession) PendingDefaultAdmin() (struct {
	NewAdmin common.Address
	Schedule *big.Int
}, error) {
	return _MLS.Contract.PendingDefaultAdmin(&_MLS.CallOpts)
}

// PendingDefaultAdmin is a free data retrieval call binding the contract method 0xcf6eefb7.
//
// Solidity: function pendingDefaultAdmin() view returns(address newAdmin, uint48 schedule)
func (_MLS *MLSCallerSession) PendingDefaultAdmin() (struct {
	NewAdmin common.Address
	Schedule *big.Int
}, error) {
	return _MLS.Contract.PendingDefaultAdmin(&_MLS.CallOpts)
}

// PendingDefaultAdminDelay is a free data retrieval call binding the contract method 0xa1eda53c.
//
// Solidity: function pendingDefaultAdminDelay() view returns(uint48 newDelay, uint48 schedule)
func (_MLS *MLSCaller) PendingDefaultAdminDelay(opts *bind.CallOpts) (struct {
	NewDelay *big.Int
	Schedule *big.Int
}, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "pendingDefaultAdminDelay")

	outstruct := new(struct {
		NewDelay *big.Int
		Schedule *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.NewDelay = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Schedule = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// PendingDefaultAdminDelay is a free data retrieval call binding the contract method 0xa1eda53c.
//
// Solidity: function pendingDefaultAdminDelay() view returns(uint48 newDelay, uint48 schedule)
func (_MLS *MLSSession) PendingDefaultAdminDelay() (struct {
	NewDelay *big.Int
	Schedule *big.Int
}, error) {
	return _MLS.Contract.PendingDefaultAdminDelay(&_MLS.CallOpts)
}

// PendingDefaultAdminDelay is a free data retrieval call binding the contract method 0xa1eda53c.
//
// Solidity: function pendingDefaultAdminDelay() view returns(uint48 newDelay, uint48 schedule)
func (_MLS *MLSCallerSession) PendingDefaultAdminDelay() (struct {
	NewDelay *big.Int
	Schedule *big.Int
}, error) {
	return _MLS.Contract.PendingDefaultAdminDelay(&_MLS.CallOpts)
}

// PreSyncSupply is a free data retrieval call binding the contract method 0x3141b2d7.
//
// Solidity: function preSyncSupply() view returns(uint96)
func (_MLS *MLSCaller) PreSyncSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "preSyncSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreSyncSupply is a free data retrieval call binding the contract method 0x3141b2d7.
//
// Solidity: function preSyncSupply() view returns(uint96)
func (_MLS *MLSSession) PreSyncSupply() (*big.Int, error) {
	return _MLS.Contract.PreSyncSupply(&_MLS.CallOpts)
}

// PreSyncSupply is a free data retrieval call binding the contract method 0x3141b2d7.
//
// Solidity: function preSyncSupply() view returns(uint96)
func (_MLS *MLSCallerSession) PreSyncSupply() (*big.Int, error) {
	return _MLS.Contract.PreSyncSupply(&_MLS.CallOpts)
}

// RebasePaused is a free data retrieval call binding the contract method 0x53ca9f24.
//
// Solidity: function rebasePaused() view returns(bool)
func (_MLS *MLSCaller) RebasePaused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "rebasePaused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// RebasePaused is a free data retrieval call binding the contract method 0x53ca9f24.
//
// Solidity: function rebasePaused() view returns(bool)
func (_MLS *MLSSession) RebasePaused() (bool, error) {
	return _MLS.Contract.RebasePaused(&_MLS.CallOpts)
}

// RebasePaused is a free data retrieval call binding the contract method 0x53ca9f24.
//
// Solidity: function rebasePaused() view returns(bool)
func (_MLS *MLSCallerSession) RebasePaused() (bool, error) {
	return _MLS.Contract.RebasePaused(&_MLS.CallOpts)
}

// RewardsToSync is a free data retrieval call binding the contract method 0x7478c9e0.
//
// Solidity: function rewardsToSync() view returns(uint96)
func (_MLS *MLSCaller) RewardsToSync(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "rewardsToSync")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RewardsToSync is a free data retrieval call binding the contract method 0x7478c9e0.
//
// Solidity: function rewardsToSync() view returns(uint96)
func (_MLS *MLSSession) RewardsToSync() (*big.Int, error) {
	return _MLS.Contract.RewardsToSync(&_MLS.CallOpts)
}

// RewardsToSync is a free data retrieval call binding the contract method 0x7478c9e0.
//
// Solidity: function rewardsToSync() view returns(uint96)
func (_MLS *MLSCallerSession) RewardsToSync() (*big.Int, error) {
	return _MLS.Contract.RewardsToSync(&_MLS.CallOpts)
}

// ShareDecimals is a free data retrieval call binding the contract method 0x3af8e5eb.
//
// Solidity: function shareDecimals() view returns(uint256)
func (_MLS *MLSCaller) ShareDecimals(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "shareDecimals")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ShareDecimals is a free data retrieval call binding the contract method 0x3af8e5eb.
//
// Solidity: function shareDecimals() view returns(uint256)
func (_MLS *MLSSession) ShareDecimals() (*big.Int, error) {
	return _MLS.Contract.ShareDecimals(&_MLS.CallOpts)
}

// ShareDecimals is a free data retrieval call binding the contract method 0x3af8e5eb.
//
// Solidity: function shareDecimals() view returns(uint256)
func (_MLS *MLSCallerSession) ShareDecimals() (*big.Int, error) {
	return _MLS.Contract.ShareDecimals(&_MLS.CallOpts)
}

// SharesOf is a free data retrieval call binding the contract method 0xf5eb42dc.
//
// Solidity: function sharesOf(address who) view returns(uint256)
func (_MLS *MLSCaller) SharesOf(opts *bind.CallOpts, who common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "sharesOf", who)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SharesOf is a free data retrieval call binding the contract method 0xf5eb42dc.
//
// Solidity: function sharesOf(address who) view returns(uint256)
func (_MLS *MLSSession) SharesOf(who common.Address) (*big.Int, error) {
	return _MLS.Contract.SharesOf(&_MLS.CallOpts, who)
}

// SharesOf is a free data retrieval call binding the contract method 0xf5eb42dc.
//
// Solidity: function sharesOf(address who) view returns(uint256)
func (_MLS *MLSCallerSession) SharesOf(who common.Address) (*big.Int, error) {
	return _MLS.Contract.SharesOf(&_MLS.CallOpts, who)
}

// SharesToBalance is a free data retrieval call binding the contract method 0x53735f37.
//
// Solidity: function sharesToBalance(uint256 shares) view returns(uint256)
func (_MLS *MLSCaller) SharesToBalance(opts *bind.CallOpts, shares *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "sharesToBalance", shares)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SharesToBalance is a free data retrieval call binding the contract method 0x53735f37.
//
// Solidity: function sharesToBalance(uint256 shares) view returns(uint256)
func (_MLS *MLSSession) SharesToBalance(shares *big.Int) (*big.Int, error) {
	return _MLS.Contract.SharesToBalance(&_MLS.CallOpts, shares)
}

// SharesToBalance is a free data retrieval call binding the contract method 0x53735f37.
//
// Solidity: function sharesToBalance(uint256 shares) view returns(uint256)
func (_MLS *MLSCallerSession) SharesToBalance(shares *big.Int) (*big.Int, error) {
	return _MLS.Contract.SharesToBalance(&_MLS.CallOpts, shares)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_MLS *MLSCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_MLS *MLSSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _MLS.Contract.SupportsInterface(&_MLS.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_MLS *MLSCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _MLS.Contract.SupportsInterface(&_MLS.CallOpts, interfaceId)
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

// SyncEnd is a free data retrieval call binding the contract method 0x0b80d4f3.
//
// Solidity: function syncEnd() view returns(uint32)
func (_MLS *MLSCaller) SyncEnd(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "syncEnd")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// SyncEnd is a free data retrieval call binding the contract method 0x0b80d4f3.
//
// Solidity: function syncEnd() view returns(uint32)
func (_MLS *MLSSession) SyncEnd() (uint32, error) {
	return _MLS.Contract.SyncEnd(&_MLS.CallOpts)
}

// SyncEnd is a free data retrieval call binding the contract method 0x0b80d4f3.
//
// Solidity: function syncEnd() view returns(uint32)
func (_MLS *MLSCallerSession) SyncEnd() (uint32, error) {
	return _MLS.Contract.SyncEnd(&_MLS.CallOpts)
}

// SyncStart is a free data retrieval call binding the contract method 0x07655464.
//
// Solidity: function syncStart() view returns(uint32)
func (_MLS *MLSCaller) SyncStart(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "syncStart")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// SyncStart is a free data retrieval call binding the contract method 0x07655464.
//
// Solidity: function syncStart() view returns(uint32)
func (_MLS *MLSSession) SyncStart() (uint32, error) {
	return _MLS.Contract.SyncStart(&_MLS.CallOpts)
}

// SyncStart is a free data retrieval call binding the contract method 0x07655464.
//
// Solidity: function syncStart() view returns(uint32)
func (_MLS *MLSCallerSession) SyncStart() (uint32, error) {
	return _MLS.Contract.SyncStart(&_MLS.CallOpts)
}

// TotalShares is a free data retrieval call binding the contract method 0x3a98ef39.
//
// Solidity: function totalShares() view returns(uint256)
func (_MLS *MLSCaller) TotalShares(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "totalShares")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalShares is a free data retrieval call binding the contract method 0x3a98ef39.
//
// Solidity: function totalShares() view returns(uint256)
func (_MLS *MLSSession) TotalShares() (*big.Int, error) {
	return _MLS.Contract.TotalShares(&_MLS.CallOpts)
}

// TotalShares is a free data retrieval call binding the contract method 0x3a98ef39.
//
// Solidity: function totalShares() view returns(uint256)
func (_MLS *MLSCallerSession) TotalShares() (*big.Int, error) {
	return _MLS.Contract.TotalShares(&_MLS.CallOpts)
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

// TotalSupplyAt is a free data retrieval call binding the contract method 0x981b24d0.
//
// Solidity: function totalSupplyAt(uint256 timepoint) view returns(uint256)
func (_MLS *MLSCaller) TotalSupplyAt(opts *bind.CallOpts, timepoint *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "totalSupplyAt", timepoint)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupplyAt is a free data retrieval call binding the contract method 0x981b24d0.
//
// Solidity: function totalSupplyAt(uint256 timepoint) view returns(uint256)
func (_MLS *MLSSession) TotalSupplyAt(timepoint *big.Int) (*big.Int, error) {
	return _MLS.Contract.TotalSupplyAt(&_MLS.CallOpts, timepoint)
}

// TotalSupplyAt is a free data retrieval call binding the contract method 0x981b24d0.
//
// Solidity: function totalSupplyAt(uint256 timepoint) view returns(uint256)
func (_MLS *MLSCallerSession) TotalSupplyAt(timepoint *big.Int) (*big.Int, error) {
	return _MLS.Contract.TotalSupplyAt(&_MLS.CallOpts, timepoint)
}

// TotalSupplyRaw is a free data retrieval call binding the contract method 0x94086eca.
//
// Solidity: function totalSupplyRaw() view returns(uint256)
func (_MLS *MLSCaller) TotalSupplyRaw(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "totalSupplyRaw")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupplyRaw is a free data retrieval call binding the contract method 0x94086eca.
//
// Solidity: function totalSupplyRaw() view returns(uint256)
func (_MLS *MLSSession) TotalSupplyRaw() (*big.Int, error) {
	return _MLS.Contract.TotalSupplyRaw(&_MLS.CallOpts)
}

// TotalSupplyRaw is a free data retrieval call binding the contract method 0x94086eca.
//
// Solidity: function totalSupplyRaw() view returns(uint256)
func (_MLS *MLSCallerSession) TotalSupplyRaw() (*big.Int, error) {
	return _MLS.Contract.TotalSupplyRaw(&_MLS.CallOpts)
}

// TransferPaused is a free data retrieval call binding the contract method 0xfb2cb34e.
//
// Solidity: function transferPaused() view returns(bool)
func (_MLS *MLSCaller) TransferPaused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MLS.contract.Call(opts, &out, "transferPaused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// TransferPaused is a free data retrieval call binding the contract method 0xfb2cb34e.
//
// Solidity: function transferPaused() view returns(bool)
func (_MLS *MLSSession) TransferPaused() (bool, error) {
	return _MLS.Contract.TransferPaused(&_MLS.CallOpts)
}

// TransferPaused is a free data retrieval call binding the contract method 0xfb2cb34e.
//
// Solidity: function transferPaused() view returns(bool)
func (_MLS *MLSCallerSession) TransferPaused() (bool, error) {
	return _MLS.Contract.TransferPaused(&_MLS.CallOpts)
}

// AcceptDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xcefc1429.
//
// Solidity: function acceptDefaultAdminTransfer() returns()
func (_MLS *MLSTransactor) AcceptDefaultAdminTransfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "acceptDefaultAdminTransfer")
}

// AcceptDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xcefc1429.
//
// Solidity: function acceptDefaultAdminTransfer() returns()
func (_MLS *MLSSession) AcceptDefaultAdminTransfer() (*types.Transaction, error) {
	return _MLS.Contract.AcceptDefaultAdminTransfer(&_MLS.TransactOpts)
}

// AcceptDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xcefc1429.
//
// Solidity: function acceptDefaultAdminTransfer() returns()
func (_MLS *MLSTransactorSession) AcceptDefaultAdminTransfer() (*types.Transaction, error) {
	return _MLS.Contract.AcceptDefaultAdminTransfer(&_MLS.TransactOpts)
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

// BeginDefaultAdminTransfer is a paid mutator transaction binding the contract method 0x634e93da.
//
// Solidity: function beginDefaultAdminTransfer(address newAdmin) returns()
func (_MLS *MLSTransactor) BeginDefaultAdminTransfer(opts *bind.TransactOpts, newAdmin common.Address) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "beginDefaultAdminTransfer", newAdmin)
}

// BeginDefaultAdminTransfer is a paid mutator transaction binding the contract method 0x634e93da.
//
// Solidity: function beginDefaultAdminTransfer(address newAdmin) returns()
func (_MLS *MLSSession) BeginDefaultAdminTransfer(newAdmin common.Address) (*types.Transaction, error) {
	return _MLS.Contract.BeginDefaultAdminTransfer(&_MLS.TransactOpts, newAdmin)
}

// BeginDefaultAdminTransfer is a paid mutator transaction binding the contract method 0x634e93da.
//
// Solidity: function beginDefaultAdminTransfer(address newAdmin) returns()
func (_MLS *MLSTransactorSession) BeginDefaultAdminTransfer(newAdmin common.Address) (*types.Transaction, error) {
	return _MLS.Contract.BeginDefaultAdminTransfer(&_MLS.TransactOpts, newAdmin)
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

// CancelDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xd602b9fd.
//
// Solidity: function cancelDefaultAdminTransfer() returns()
func (_MLS *MLSTransactor) CancelDefaultAdminTransfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "cancelDefaultAdminTransfer")
}

// CancelDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xd602b9fd.
//
// Solidity: function cancelDefaultAdminTransfer() returns()
func (_MLS *MLSSession) CancelDefaultAdminTransfer() (*types.Transaction, error) {
	return _MLS.Contract.CancelDefaultAdminTransfer(&_MLS.TransactOpts)
}

// CancelDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xd602b9fd.
//
// Solidity: function cancelDefaultAdminTransfer() returns()
func (_MLS *MLSTransactorSession) CancelDefaultAdminTransfer() (*types.Transaction, error) {
	return _MLS.Contract.CancelDefaultAdminTransfer(&_MLS.TransactOpts)
}

// ChangeDefaultAdminDelay is a paid mutator transaction binding the contract method 0x649a5ec7.
//
// Solidity: function changeDefaultAdminDelay(uint48 newDelay) returns()
func (_MLS *MLSTransactor) ChangeDefaultAdminDelay(opts *bind.TransactOpts, newDelay *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "changeDefaultAdminDelay", newDelay)
}

// ChangeDefaultAdminDelay is a paid mutator transaction binding the contract method 0x649a5ec7.
//
// Solidity: function changeDefaultAdminDelay(uint48 newDelay) returns()
func (_MLS *MLSSession) ChangeDefaultAdminDelay(newDelay *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.ChangeDefaultAdminDelay(&_MLS.TransactOpts, newDelay)
}

// ChangeDefaultAdminDelay is a paid mutator transaction binding the contract method 0x649a5ec7.
//
// Solidity: function changeDefaultAdminDelay(uint48 newDelay) returns()
func (_MLS *MLSTransactorSession) ChangeDefaultAdminDelay(newDelay *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.ChangeDefaultAdminDelay(&_MLS.TransactOpts, newDelay)
}

// Delegate is a paid mutator transaction binding the contract method 0x5c19a95c.
//
// Solidity: function delegate(address ) returns()
func (_MLS *MLSTransactor) Delegate(opts *bind.TransactOpts, arg0 common.Address) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "delegate", arg0)
}

// Delegate is a paid mutator transaction binding the contract method 0x5c19a95c.
//
// Solidity: function delegate(address ) returns()
func (_MLS *MLSSession) Delegate(arg0 common.Address) (*types.Transaction, error) {
	return _MLS.Contract.Delegate(&_MLS.TransactOpts, arg0)
}

// Delegate is a paid mutator transaction binding the contract method 0x5c19a95c.
//
// Solidity: function delegate(address ) returns()
func (_MLS *MLSTransactorSession) Delegate(arg0 common.Address) (*types.Transaction, error) {
	return _MLS.Contract.Delegate(&_MLS.TransactOpts, arg0)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_MLS *MLSTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_MLS *MLSSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MLS.Contract.GrantRole(&_MLS.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_MLS *MLSTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MLS.Contract.GrantRole(&_MLS.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0xe34fed82.
//
// Solidity: function initialize(string name_, string symbol_, uint8 decimals_, address gov_, uint256 initialSupply_, address burner, address minter, address rebaser) returns()
func (_MLS *MLSTransactor) Initialize(opts *bind.TransactOpts, name_ string, symbol_ string, decimals_ uint8, gov_ common.Address, initialSupply_ *big.Int, burner common.Address, minter common.Address, rebaser common.Address) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "initialize", name_, symbol_, decimals_, gov_, initialSupply_, burner, minter, rebaser)
}

// Initialize is a paid mutator transaction binding the contract method 0xe34fed82.
//
// Solidity: function initialize(string name_, string symbol_, uint8 decimals_, address gov_, uint256 initialSupply_, address burner, address minter, address rebaser) returns()
func (_MLS *MLSSession) Initialize(name_ string, symbol_ string, decimals_ uint8, gov_ common.Address, initialSupply_ *big.Int, burner common.Address, minter common.Address, rebaser common.Address) (*types.Transaction, error) {
	return _MLS.Contract.Initialize(&_MLS.TransactOpts, name_, symbol_, decimals_, gov_, initialSupply_, burner, minter, rebaser)
}

// Initialize is a paid mutator transaction binding the contract method 0xe34fed82.
//
// Solidity: function initialize(string name_, string symbol_, uint8 decimals_, address gov_, uint256 initialSupply_, address burner, address minter, address rebaser) returns()
func (_MLS *MLSTransactorSession) Initialize(name_ string, symbol_ string, decimals_ uint8, gov_ common.Address, initialSupply_ *big.Int, burner common.Address, minter common.Address, rebaser common.Address) (*types.Transaction, error) {
	return _MLS.Contract.Initialize(&_MLS.TransactOpts, name_, symbol_, decimals_, gov_, initialSupply_, burner, minter, rebaser)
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

// PauseBurn is a paid mutator transaction binding the contract method 0x1be8db96.
//
// Solidity: function pauseBurn(bool status) returns(bool)
func (_MLS *MLSTransactor) PauseBurn(opts *bind.TransactOpts, status bool) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "pauseBurn", status)
}

// PauseBurn is a paid mutator transaction binding the contract method 0x1be8db96.
//
// Solidity: function pauseBurn(bool status) returns(bool)
func (_MLS *MLSSession) PauseBurn(status bool) (*types.Transaction, error) {
	return _MLS.Contract.PauseBurn(&_MLS.TransactOpts, status)
}

// PauseBurn is a paid mutator transaction binding the contract method 0x1be8db96.
//
// Solidity: function pauseBurn(bool status) returns(bool)
func (_MLS *MLSTransactorSession) PauseBurn(status bool) (*types.Transaction, error) {
	return _MLS.Contract.PauseBurn(&_MLS.TransactOpts, status)
}

// PauseMint is a paid mutator transaction binding the contract method 0xf30e6e77.
//
// Solidity: function pauseMint(bool status) returns(bool)
func (_MLS *MLSTransactor) PauseMint(opts *bind.TransactOpts, status bool) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "pauseMint", status)
}

// PauseMint is a paid mutator transaction binding the contract method 0xf30e6e77.
//
// Solidity: function pauseMint(bool status) returns(bool)
func (_MLS *MLSSession) PauseMint(status bool) (*types.Transaction, error) {
	return _MLS.Contract.PauseMint(&_MLS.TransactOpts, status)
}

// PauseMint is a paid mutator transaction binding the contract method 0xf30e6e77.
//
// Solidity: function pauseMint(bool status) returns(bool)
func (_MLS *MLSTransactorSession) PauseMint(status bool) (*types.Transaction, error) {
	return _MLS.Contract.PauseMint(&_MLS.TransactOpts, status)
}

// PauseRebase is a paid mutator transaction binding the contract method 0xf3ab777b.
//
// Solidity: function pauseRebase(bool status) returns(bool)
func (_MLS *MLSTransactor) PauseRebase(opts *bind.TransactOpts, status bool) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "pauseRebase", status)
}

// PauseRebase is a paid mutator transaction binding the contract method 0xf3ab777b.
//
// Solidity: function pauseRebase(bool status) returns(bool)
func (_MLS *MLSSession) PauseRebase(status bool) (*types.Transaction, error) {
	return _MLS.Contract.PauseRebase(&_MLS.TransactOpts, status)
}

// PauseRebase is a paid mutator transaction binding the contract method 0xf3ab777b.
//
// Solidity: function pauseRebase(bool status) returns(bool)
func (_MLS *MLSTransactorSession) PauseRebase(status bool) (*types.Transaction, error) {
	return _MLS.Contract.PauseRebase(&_MLS.TransactOpts, status)
}

// PauseTransfer is a paid mutator transaction binding the contract method 0x1ecc17c4.
//
// Solidity: function pauseTransfer(bool status) returns(bool)
func (_MLS *MLSTransactor) PauseTransfer(opts *bind.TransactOpts, status bool) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "pauseTransfer", status)
}

// PauseTransfer is a paid mutator transaction binding the contract method 0x1ecc17c4.
//
// Solidity: function pauseTransfer(bool status) returns(bool)
func (_MLS *MLSSession) PauseTransfer(status bool) (*types.Transaction, error) {
	return _MLS.Contract.PauseTransfer(&_MLS.TransactOpts, status)
}

// PauseTransfer is a paid mutator transaction binding the contract method 0x1ecc17c4.
//
// Solidity: function pauseTransfer(bool status) returns(bool)
func (_MLS *MLSTransactorSession) PauseTransfer(status bool) (*types.Transaction, error) {
	return _MLS.Contract.PauseTransfer(&_MLS.TransactOpts, status)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_MLS *MLSTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_MLS *MLSSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MLS.Contract.RenounceRole(&_MLS.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_MLS *MLSTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MLS.Contract.RenounceRole(&_MLS.TransactOpts, role, account)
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

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_MLS *MLSTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_MLS *MLSSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MLS.Contract.RevokeRole(&_MLS.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_MLS *MLSTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _MLS.Contract.RevokeRole(&_MLS.TransactOpts, role, account)
}

// RollbackDefaultAdminDelay is a paid mutator transaction binding the contract method 0x0aa6220b.
//
// Solidity: function rollbackDefaultAdminDelay() returns()
func (_MLS *MLSTransactor) RollbackDefaultAdminDelay(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "rollbackDefaultAdminDelay")
}

// RollbackDefaultAdminDelay is a paid mutator transaction binding the contract method 0x0aa6220b.
//
// Solidity: function rollbackDefaultAdminDelay() returns()
func (_MLS *MLSSession) RollbackDefaultAdminDelay() (*types.Transaction, error) {
	return _MLS.Contract.RollbackDefaultAdminDelay(&_MLS.TransactOpts)
}

// RollbackDefaultAdminDelay is a paid mutator transaction binding the contract method 0x0aa6220b.
//
// Solidity: function rollbackDefaultAdminDelay() returns()
func (_MLS *MLSTransactorSession) RollbackDefaultAdminDelay() (*types.Transaction, error) {
	return _MLS.Contract.RollbackDefaultAdminDelay(&_MLS.TransactOpts)
}

// SyncSupply is a paid mutator transaction binding the contract method 0x8f490d70.
//
// Solidity: function syncSupply(uint256 epoch, uint256 newSupply, uint256 syncInterval) returns(bool)
func (_MLS *MLSTransactor) SyncSupply(opts *bind.TransactOpts, epoch *big.Int, newSupply *big.Int, syncInterval *big.Int) (*types.Transaction, error) {
	return _MLS.contract.Transact(opts, "syncSupply", epoch, newSupply, syncInterval)
}

// SyncSupply is a paid mutator transaction binding the contract method 0x8f490d70.
//
// Solidity: function syncSupply(uint256 epoch, uint256 newSupply, uint256 syncInterval) returns(bool)
func (_MLS *MLSSession) SyncSupply(epoch *big.Int, newSupply *big.Int, syncInterval *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.SyncSupply(&_MLS.TransactOpts, epoch, newSupply, syncInterval)
}

// SyncSupply is a paid mutator transaction binding the contract method 0x8f490d70.
//
// Solidity: function syncSupply(uint256 epoch, uint256 newSupply, uint256 syncInterval) returns(bool)
func (_MLS *MLSTransactorSession) SyncSupply(epoch *big.Int, newSupply *big.Int, syncInterval *big.Int) (*types.Transaction, error) {
	return _MLS.Contract.SyncSupply(&_MLS.TransactOpts, epoch, newSupply, syncInterval)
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

// MLSDefaultAdminDelayChangeCanceledIterator is returned from FilterDefaultAdminDelayChangeCanceled and is used to iterate over the raw logs and unpacked data for DefaultAdminDelayChangeCanceled events raised by the MLS contract.
type MLSDefaultAdminDelayChangeCanceledIterator struct {
	Event *MLSDefaultAdminDelayChangeCanceled // Event containing the contract specifics and raw log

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
func (it *MLSDefaultAdminDelayChangeCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSDefaultAdminDelayChangeCanceled)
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
		it.Event = new(MLSDefaultAdminDelayChangeCanceled)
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
func (it *MLSDefaultAdminDelayChangeCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSDefaultAdminDelayChangeCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSDefaultAdminDelayChangeCanceled represents a DefaultAdminDelayChangeCanceled event raised by the MLS contract.
type MLSDefaultAdminDelayChangeCanceled struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminDelayChangeCanceled is a free log retrieval operation binding the contract event 0x2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5.
//
// Solidity: event DefaultAdminDelayChangeCanceled()
func (_MLS *MLSFilterer) FilterDefaultAdminDelayChangeCanceled(opts *bind.FilterOpts) (*MLSDefaultAdminDelayChangeCanceledIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "DefaultAdminDelayChangeCanceled")
	if err != nil {
		return nil, err
	}
	return &MLSDefaultAdminDelayChangeCanceledIterator{contract: _MLS.contract, event: "DefaultAdminDelayChangeCanceled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminDelayChangeCanceled is a free log subscription operation binding the contract event 0x2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5.
//
// Solidity: event DefaultAdminDelayChangeCanceled()
func (_MLS *MLSFilterer) WatchDefaultAdminDelayChangeCanceled(opts *bind.WatchOpts, sink chan<- *MLSDefaultAdminDelayChangeCanceled) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "DefaultAdminDelayChangeCanceled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSDefaultAdminDelayChangeCanceled)
				if err := _MLS.contract.UnpackLog(event, "DefaultAdminDelayChangeCanceled", log); err != nil {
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

// ParseDefaultAdminDelayChangeCanceled is a log parse operation binding the contract event 0x2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5.
//
// Solidity: event DefaultAdminDelayChangeCanceled()
func (_MLS *MLSFilterer) ParseDefaultAdminDelayChangeCanceled(log types.Log) (*MLSDefaultAdminDelayChangeCanceled, error) {
	event := new(MLSDefaultAdminDelayChangeCanceled)
	if err := _MLS.contract.UnpackLog(event, "DefaultAdminDelayChangeCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSDefaultAdminDelayChangeScheduledIterator is returned from FilterDefaultAdminDelayChangeScheduled and is used to iterate over the raw logs and unpacked data for DefaultAdminDelayChangeScheduled events raised by the MLS contract.
type MLSDefaultAdminDelayChangeScheduledIterator struct {
	Event *MLSDefaultAdminDelayChangeScheduled // Event containing the contract specifics and raw log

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
func (it *MLSDefaultAdminDelayChangeScheduledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSDefaultAdminDelayChangeScheduled)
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
		it.Event = new(MLSDefaultAdminDelayChangeScheduled)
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
func (it *MLSDefaultAdminDelayChangeScheduledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSDefaultAdminDelayChangeScheduledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSDefaultAdminDelayChangeScheduled represents a DefaultAdminDelayChangeScheduled event raised by the MLS contract.
type MLSDefaultAdminDelayChangeScheduled struct {
	NewDelay       *big.Int
	EffectSchedule *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminDelayChangeScheduled is a free log retrieval operation binding the contract event 0xf1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b.
//
// Solidity: event DefaultAdminDelayChangeScheduled(uint48 newDelay, uint48 effectSchedule)
func (_MLS *MLSFilterer) FilterDefaultAdminDelayChangeScheduled(opts *bind.FilterOpts) (*MLSDefaultAdminDelayChangeScheduledIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "DefaultAdminDelayChangeScheduled")
	if err != nil {
		return nil, err
	}
	return &MLSDefaultAdminDelayChangeScheduledIterator{contract: _MLS.contract, event: "DefaultAdminDelayChangeScheduled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminDelayChangeScheduled is a free log subscription operation binding the contract event 0xf1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b.
//
// Solidity: event DefaultAdminDelayChangeScheduled(uint48 newDelay, uint48 effectSchedule)
func (_MLS *MLSFilterer) WatchDefaultAdminDelayChangeScheduled(opts *bind.WatchOpts, sink chan<- *MLSDefaultAdminDelayChangeScheduled) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "DefaultAdminDelayChangeScheduled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSDefaultAdminDelayChangeScheduled)
				if err := _MLS.contract.UnpackLog(event, "DefaultAdminDelayChangeScheduled", log); err != nil {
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

// ParseDefaultAdminDelayChangeScheduled is a log parse operation binding the contract event 0xf1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b.
//
// Solidity: event DefaultAdminDelayChangeScheduled(uint48 newDelay, uint48 effectSchedule)
func (_MLS *MLSFilterer) ParseDefaultAdminDelayChangeScheduled(log types.Log) (*MLSDefaultAdminDelayChangeScheduled, error) {
	event := new(MLSDefaultAdminDelayChangeScheduled)
	if err := _MLS.contract.UnpackLog(event, "DefaultAdminDelayChangeScheduled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSDefaultAdminTransferCanceledIterator is returned from FilterDefaultAdminTransferCanceled and is used to iterate over the raw logs and unpacked data for DefaultAdminTransferCanceled events raised by the MLS contract.
type MLSDefaultAdminTransferCanceledIterator struct {
	Event *MLSDefaultAdminTransferCanceled // Event containing the contract specifics and raw log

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
func (it *MLSDefaultAdminTransferCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSDefaultAdminTransferCanceled)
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
		it.Event = new(MLSDefaultAdminTransferCanceled)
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
func (it *MLSDefaultAdminTransferCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSDefaultAdminTransferCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSDefaultAdminTransferCanceled represents a DefaultAdminTransferCanceled event raised by the MLS contract.
type MLSDefaultAdminTransferCanceled struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminTransferCanceled is a free log retrieval operation binding the contract event 0x8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109.
//
// Solidity: event DefaultAdminTransferCanceled()
func (_MLS *MLSFilterer) FilterDefaultAdminTransferCanceled(opts *bind.FilterOpts) (*MLSDefaultAdminTransferCanceledIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "DefaultAdminTransferCanceled")
	if err != nil {
		return nil, err
	}
	return &MLSDefaultAdminTransferCanceledIterator{contract: _MLS.contract, event: "DefaultAdminTransferCanceled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminTransferCanceled is a free log subscription operation binding the contract event 0x8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109.
//
// Solidity: event DefaultAdminTransferCanceled()
func (_MLS *MLSFilterer) WatchDefaultAdminTransferCanceled(opts *bind.WatchOpts, sink chan<- *MLSDefaultAdminTransferCanceled) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "DefaultAdminTransferCanceled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSDefaultAdminTransferCanceled)
				if err := _MLS.contract.UnpackLog(event, "DefaultAdminTransferCanceled", log); err != nil {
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

// ParseDefaultAdminTransferCanceled is a log parse operation binding the contract event 0x8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109.
//
// Solidity: event DefaultAdminTransferCanceled()
func (_MLS *MLSFilterer) ParseDefaultAdminTransferCanceled(log types.Log) (*MLSDefaultAdminTransferCanceled, error) {
	event := new(MLSDefaultAdminTransferCanceled)
	if err := _MLS.contract.UnpackLog(event, "DefaultAdminTransferCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSDefaultAdminTransferScheduledIterator is returned from FilterDefaultAdminTransferScheduled and is used to iterate over the raw logs and unpacked data for DefaultAdminTransferScheduled events raised by the MLS contract.
type MLSDefaultAdminTransferScheduledIterator struct {
	Event *MLSDefaultAdminTransferScheduled // Event containing the contract specifics and raw log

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
func (it *MLSDefaultAdminTransferScheduledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSDefaultAdminTransferScheduled)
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
		it.Event = new(MLSDefaultAdminTransferScheduled)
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
func (it *MLSDefaultAdminTransferScheduledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSDefaultAdminTransferScheduledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSDefaultAdminTransferScheduled represents a DefaultAdminTransferScheduled event raised by the MLS contract.
type MLSDefaultAdminTransferScheduled struct {
	NewAdmin       common.Address
	AcceptSchedule *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminTransferScheduled is a free log retrieval operation binding the contract event 0x3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed6.
//
// Solidity: event DefaultAdminTransferScheduled(address indexed newAdmin, uint48 acceptSchedule)
func (_MLS *MLSFilterer) FilterDefaultAdminTransferScheduled(opts *bind.FilterOpts, newAdmin []common.Address) (*MLSDefaultAdminTransferScheduledIterator, error) {

	var newAdminRule []interface{}
	for _, newAdminItem := range newAdmin {
		newAdminRule = append(newAdminRule, newAdminItem)
	}

	logs, sub, err := _MLS.contract.FilterLogs(opts, "DefaultAdminTransferScheduled", newAdminRule)
	if err != nil {
		return nil, err
	}
	return &MLSDefaultAdminTransferScheduledIterator{contract: _MLS.contract, event: "DefaultAdminTransferScheduled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminTransferScheduled is a free log subscription operation binding the contract event 0x3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed6.
//
// Solidity: event DefaultAdminTransferScheduled(address indexed newAdmin, uint48 acceptSchedule)
func (_MLS *MLSFilterer) WatchDefaultAdminTransferScheduled(opts *bind.WatchOpts, sink chan<- *MLSDefaultAdminTransferScheduled, newAdmin []common.Address) (event.Subscription, error) {

	var newAdminRule []interface{}
	for _, newAdminItem := range newAdmin {
		newAdminRule = append(newAdminRule, newAdminItem)
	}

	logs, sub, err := _MLS.contract.WatchLogs(opts, "DefaultAdminTransferScheduled", newAdminRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSDefaultAdminTransferScheduled)
				if err := _MLS.contract.UnpackLog(event, "DefaultAdminTransferScheduled", log); err != nil {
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

// ParseDefaultAdminTransferScheduled is a log parse operation binding the contract event 0x3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed6.
//
// Solidity: event DefaultAdminTransferScheduled(address indexed newAdmin, uint48 acceptSchedule)
func (_MLS *MLSFilterer) ParseDefaultAdminTransferScheduled(log types.Log) (*MLSDefaultAdminTransferScheduled, error) {
	event := new(MLSDefaultAdminTransferScheduled)
	if err := _MLS.contract.UnpackLog(event, "DefaultAdminTransferScheduled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the MLS contract.
type MLSInitializedIterator struct {
	Event *MLSInitialized // Event containing the contract specifics and raw log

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
func (it *MLSInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSInitialized)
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
		it.Event = new(MLSInitialized)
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
func (it *MLSInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSInitialized represents a Initialized event raised by the MLS contract.
type MLSInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_MLS *MLSFilterer) FilterInitialized(opts *bind.FilterOpts) (*MLSInitializedIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &MLSInitializedIterator{contract: _MLS.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_MLS *MLSFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *MLSInitialized) (event.Subscription, error) {

	logs, sub, err := _MLS.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSInitialized)
				if err := _MLS.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_MLS *MLSFilterer) ParseInitialized(log types.Log) (*MLSInitialized, error) {
	event := new(MLSInitialized)
	if err := _MLS.contract.UnpackLog(event, "Initialized", log); err != nil {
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
	Epoch          *big.Int
	CurrentSupply  *big.Int
	NewSupply      *big.Int
	RebaseInterval *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterRebase is a free log retrieval operation binding the contract event 0x73fc076a6dc311c86aa8be0baa48f246eeb171cb2728ea07541508e63767d9de.
//
// Solidity: event Rebase(uint256 epoch, uint256 currentSupply, uint256 newSupply, uint256 rebaseInterval)
func (_MLS *MLSFilterer) FilterRebase(opts *bind.FilterOpts) (*MLSRebaseIterator, error) {

	logs, sub, err := _MLS.contract.FilterLogs(opts, "Rebase")
	if err != nil {
		return nil, err
	}
	return &MLSRebaseIterator{contract: _MLS.contract, event: "Rebase", logs: logs, sub: sub}, nil
}

// WatchRebase is a free log subscription operation binding the contract event 0x73fc076a6dc311c86aa8be0baa48f246eeb171cb2728ea07541508e63767d9de.
//
// Solidity: event Rebase(uint256 epoch, uint256 currentSupply, uint256 newSupply, uint256 rebaseInterval)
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

// ParseRebase is a log parse operation binding the contract event 0x73fc076a6dc311c86aa8be0baa48f246eeb171cb2728ea07541508e63767d9de.
//
// Solidity: event Rebase(uint256 epoch, uint256 currentSupply, uint256 newSupply, uint256 rebaseInterval)
func (_MLS *MLSFilterer) ParseRebase(log types.Log) (*MLSRebase, error) {
	event := new(MLSRebase)
	if err := _MLS.contract.UnpackLog(event, "Rebase", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the MLS contract.
type MLSRoleAdminChangedIterator struct {
	Event *MLSRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *MLSRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSRoleAdminChanged)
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
		it.Event = new(MLSRoleAdminChanged)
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
func (it *MLSRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSRoleAdminChanged represents a RoleAdminChanged event raised by the MLS contract.
type MLSRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_MLS *MLSFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*MLSRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _MLS.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &MLSRoleAdminChangedIterator{contract: _MLS.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_MLS *MLSFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *MLSRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _MLS.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSRoleAdminChanged)
				if err := _MLS.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_MLS *MLSFilterer) ParseRoleAdminChanged(log types.Log) (*MLSRoleAdminChanged, error) {
	event := new(MLSRoleAdminChanged)
	if err := _MLS.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the MLS contract.
type MLSRoleGrantedIterator struct {
	Event *MLSRoleGranted // Event containing the contract specifics and raw log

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
func (it *MLSRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSRoleGranted)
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
		it.Event = new(MLSRoleGranted)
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
func (it *MLSRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSRoleGranted represents a RoleGranted event raised by the MLS contract.
type MLSRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_MLS *MLSFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*MLSRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _MLS.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &MLSRoleGrantedIterator{contract: _MLS.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_MLS *MLSFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *MLSRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _MLS.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSRoleGranted)
				if err := _MLS.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_MLS *MLSFilterer) ParseRoleGranted(log types.Log) (*MLSRoleGranted, error) {
	event := new(MLSRoleGranted)
	if err := _MLS.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MLSRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the MLS contract.
type MLSRoleRevokedIterator struct {
	Event *MLSRoleRevoked // Event containing the contract specifics and raw log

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
func (it *MLSRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MLSRoleRevoked)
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
		it.Event = new(MLSRoleRevoked)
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
func (it *MLSRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MLSRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MLSRoleRevoked represents a RoleRevoked event raised by the MLS contract.
type MLSRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_MLS *MLSFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*MLSRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _MLS.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &MLSRoleRevokedIterator{contract: _MLS.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_MLS *MLSFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *MLSRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _MLS.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MLSRoleRevoked)
				if err := _MLS.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_MLS *MLSFilterer) ParseRoleRevoked(log types.Log) (*MLSRoleRevoked, error) {
	event := new(MLSRoleRevoked)
	if err := _MLS.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
