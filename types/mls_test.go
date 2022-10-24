package types
//
// import (
//   "math/big"
//   "context"
//   "database/sql"
//   "testing"
//   "os"
//
//   "github.com/Mandala/go-log"
//
//   rebaserContract "github.com/thunderhead-labs/mls/contracts/rebaser"
//   mlsContract "github.com/thunderhead-labs/mls/contracts/mls"
//
//   "github.com/ethereum/go-ethereum/accounts/abi/bind"
//   "github.com/ethereum/go-ethereum/accounts/abi/bind/backends"
//   "github.com/ethereum/go-ethereum/core"
//   "github.com/ethereum/go-ethereum/common"
//   "github.com/ethereum/go-ethereum/crypto"
//   "github.com/ethereum/go-ethereum/eth"
// )
//
// var (
//   rebaserPK = "0x0000000000000000000000000000000000000000000000000000000000000001"
// )
//
// func StartTestGethNode() *GethNode {
//   genesis := core.Genesis{
//     Config: &params.ChainConfig{
//       ChainID: big.NewInt(12345),
//     },
//     Nonce:      "0x0000000000000042",
//     Difficulty: big.NewInt(1),
//     Mixhash:    common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000000"),
//     Coinbase:   common.HexToAddress("0x0000000000000000000000000000000000000000"),
//     Alloc:      core.GenesisAlloc{},
//     GasLimit:   0x47E7C4,
//     Timestamp:  "0x00",
//     ExtraData:  "0x00",
//     MixDigest:  common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000000"),
//   }
//
//   // Create node
//   n, err := node.New(&node.Config{HTTPPort: 8545, AuthPort: 8546})
//   if err != nil {
//     panic(err)
//   }
//
//   ethcfg := &ethconfig.Config{Genesis: genesis, TrieTimeout: time.Minute, TrieDirtyCache: 256, TrieCleanCache: 256, Miner: miner.Config{GasCeil: 30_000_000}}
//   ethservice, err := eth.New(n, ethcfg)
//   if err != nil {
//     panic(err)
//   }
//   if err := n.Start(); err != nil {
//     panic(err)
//   }
//   return &GethNode{
//     Eth: ethservice,
//     api: *catalyst.NewConsensusAPI(ethservice),
//   }
// }
//
// func CreateTestEVMBackend() *backends.SimulatedBackend {
//   addr := map[common.Address]core.GenesisAccount{
//     common.BytesToAddress([]byte{1}): {Balance: big.NewInt(1)},
//   }
//   alloc := core.GenesisAlloc(addr)
//   backend := backends.NewSimulatedBackend(alloc, 9000000)
//
//   return backend
// }
//
// func InitializeTestContracts(backend *backends.SimulatedBackend) (*common.Address, *common.Address, error) {
//   rebaserKey, err := crypto.HexToECDSA(rebaserPK)
//   if err != nil {
//     return nil, nil, err
//   }
//   // convert private key to an address
//   rebaserAddress := crypto.PubkeyToAddress(rebaserKey.PublicKey)
//
//   transactOpts := bind.NewKeyedTransactor(rebaserKey)
//   transactOpts.GasLimit = 9000000
//
//   // deploy the MLS contract
//   MLSAddr, _, _, err := mlsContract.DeployMLS(transactOpts, backend)
//   RebaserAddr, _, _, err := rebaserContract.DeployRebaser(transactOpts, backend, rebaserAddress, rebaserAddress, rebaserAddress)
//
//   backend.Commit()
//
//   return &MLSAddr, &RebaserAddr, err
// }
//
//
// func NewTestMLS(ctx context.Context, config *MLSConfig, db *sql.DB, logger *log.Logger, minter Minter, burner Burner, primaryNode *backends.SimulatedBackend) *MLS {
//   contractAddress := common.HexToAddress(config.MLSAddress)
//   instance, err := mlsContract.NewMLS(contractAddress, primaryNode)
//   if err != nil {
//     logger.Fatal(err)
//   }
//
//   return &MLS{
//     Config: config,
//     DB: db,
//     PrimaryNode: primaryNode,
//     MLSContract: instance,
//     Ctx: ctx,
//     Logger: logger,
//     Minter: minter,
//     Burner: burner,
//     // nil,
//   }
// }
//
// func TestCreateMLS(t *testing.T) {
//   ctx := context.Background()
//   db, err := sql.Open("sqlite3", "testing.db")
//   if err != nil {
//     t.Fatal(err)
//   }
//
//   primaryNode := TestCreateEVMBackend()
//
//   MLSAddress, RebaserAddress, err := TestInitializeContracts(primaryNode)
//   if err != nil {
//     logger.Fatal(err)
//   }
//
//   config := &MLSConfig{
//     MLSAddress: MLSAddress,
//     RebaserAddress: RebaserAddress,
//     RebaserABI: contracts.RebaserMetaData.Abi,
//     RebaserPK: "0x0000000000000000000000000000000000000000000000000000000000000001",
//     PrimaryNode: "",
//     SecondaryNode: "",
//     RewardShare: 0.5,
//   }
//
//   logger := log.New(os.Stderr)
//   m := NewMLS(ctx, config, db, logger, nil, nil, primaryNode)
//   m.InitializeState()
// }
