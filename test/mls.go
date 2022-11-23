package test 

import (
  "context"
  "database/sql"
  _ "github.com/mattn/go-sqlite3"
  "time"
  "path/filepath"
  "os"
  "encoding/hex"

  // rebaserContract "github.com/thunderhead-labs/mls/contracts/rebaser"
  mlsContract "github.com/thunderhead-labs/mls/contracts/mls"
  mTypes "github.com/thunderhead-labs/mls/types"
  "github.com/thunderhead-labs/mls/models"

  "github.com/ethereum/go-ethereum/accounts/abi/bind"
  "github.com/ethereum/go-ethereum/ethclient"
  "github.com/ethereum/go-ethereum/common"
  // "github.com/ethereum/go-ethereum/crypto"
)


func InitializeTestContracts(client *ethclient.Client) (common.Address, common.Address, error) {
  // TODO: figure out why this is not working (gas exceed allowance)

  // rebaserAddress, _, _, err := rebaserContract.DeployRebaser(bind.NewKeyedTransactor(RebaserKey), client, crypto.PubkeyToAddress(rebaserKey.PublicKey), crypto.PubkeyToAddress(rebaserKey.PublicKey), crypto.PubkeyToAddress(rebaserKey.PublicKey))
  // if err != nil {
    // fmt.Println("cannot deploy rebaser")
    // return common.Address{}, common.Address{}, err
  // }
//
  // fmt.Println("rebaser address", rebaserAddress.Hex())
  // deploy mls contract
  mlsAddress, tx, _, err := mlsContract.DeployMLS(bind.NewKeyedTransactor(RebaserKey), client)
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  _, err = bind.WaitMined(context.Background(), client, tx)
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  // auth := bind.NewKeyedTransactor(RebaserKey)

  // tx, err = mlsContract.Initialize(auth, "test", "test", 18)
  // if err != nil {
    // return common.Address{}, common.Address{}, err
  // }
//
  // _, err = bind.WaitMined(context.Background(), client, tx)
  // if err != nil {
    // return common.Address{}, common.Address{}, err
  // }

  return mlsAddress, common.Address{}, nil
}

// SetupTestMLS sets up the environment to create an MLS (geth node, initialize contracts, create a database)
func SetupTestMLSEnvironment(ctx context.Context) (*mTypes.MLSConfig, error) {
  mlsConfig := mTypes.MLSConfig{
    DBPath: "",
    MLSAddress: "",
    RebaserAddress: "",
    RebaserPK: "",
    PrimaryNode: "",
    SecondaryNode: "",
    RewardShare: 0,
    EVMReorgProtection: 0,
    RebaseInterval: 1, // rebase every block
    ChainID: 12345,
  }

  err := StartTestGethNode(ctx)
  if err != nil {
    return nil, err
  }

  IPCPath := filepath.Join(TempDir, "geth.ipc")

  // wait for IPC to be available
  for i, _ := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10} {
    _, err := os.Stat(IPCPath)
    if err == nil {
      break
    }
    if i == 10 {
      return nil, err
    }

    time.Sleep(1 * time.Second)
  }

  dbPath := filepath.Join(TempDir, "mls.db")
  db, err := sql.Open("sqlite3", dbPath)
  if err != nil {
    return nil, err
  }

  schema := models.Schema

  _, err = db.ExecContext(ctx, schema)
  if err != nil {
    return nil, err
  }

  node, err := ethclient.Dial(IPCPath)
  if err != nil {
    return nil, err
  }

  MLSAddress, RebaserAddress, err := InitializeTestContracts(node)
  if err != nil {
    return nil, err
  }

  mlsConfig.MLSAddress = MLSAddress.Hex()
  mlsConfig.RebaserAddress = RebaserAddress.Hex()
  mlsConfig.RebaserPK = "0x" + hex.EncodeToString(RebaserKey.D.Bytes())
  mlsConfig.PrimaryNode = IPCPath
  mlsConfig.DBPath = dbPath
  
  return &mlsConfig, nil
}
