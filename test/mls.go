package test 

import (
  "context"
  "database/sql"
  _ "github.com/mattn/go-sqlite3"
  "time"
  "path/filepath"
  "testing"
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

  // rebaserAddress, _, _, err := rebaserContract.DeployRebaser(bind.NewKeyedTransactor(rebaserKey), client, crypto.PubkeyToAddress(rebaserKey.PublicKey), crypto.PubkeyToAddress(rebaserKey.PublicKey), crypto.PubkeyToAddress(rebaserKey.PublicKey))
  // if err != nil {
    // fmt.Println("cannot deploy rebaser")
    // return common.Address{}, common.Address{}, err
  // }
//
  // fmt.Println("rebaser address", rebaserAddress.Hex())
  // deploy mls contract
  mlsAddress, tx, mlsContract, err := mlsContract.DeployMLS(bind.NewKeyedTransactor(rebaserKey), client)
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  _, err = bind.WaitMined(context.Background(), client, tx)
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  auth := bind.NewKeyedTransactor(rebaserKey)

  tx, err = mlsContract.Initialize(auth, "test", "test", 18) 
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  _, err = bind.WaitMined(context.Background(), client, tx)
  if err != nil {
    return common.Address{}, common.Address{}, err
  }

  return mlsAddress, common.Address{}, nil
}

func CreateTestMLS(t *testing.T, ctx context.Context, mlsConfig mTypes.MLSConfig, minterConfig MinterConfig, burnerConfig BurnerConfig, oracleConfig OracleConfig) (*mTypes.MLS, error) {
  // log to testing output
  logger := NewTestLogger(t)

  err := StartTestGethNode(ctx)
  if err != nil {
    return nil, err
  }

  IPCPath := filepath.Join(tempDir, "geth.ipc")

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

  dbPath := filepath.Join(tempDir, "mls.db")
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

  time.Sleep(5 * time.Second)

  MLSAddress, RebaserAddress, err := InitializeTestContracts(node)
  if err != nil {
    return nil, err
  }

  minter := NewMinter(nil, &minterConfig)
  burner := NewBurner(nil, &burnerConfig)
  oracle := NewOracle(nil, &oracleConfig)

  mlsConfig.MLSAddress = MLSAddress.Hex()
  mlsConfig.RebaserAddress = RebaserAddress.Hex()
  mlsConfig.RebaserPK = "0x" + hex.EncodeToString(rebaserKey.D.Bytes())
  mlsConfig.PrimaryNode = IPCPath
  
  m := mTypes.NewMLS(ctx, &mlsConfig, db, logger, minter, burner, oracle)

  minter.MLS = m
  burner.MLS = m
  oracle.MLS = m

  return m, nil
}
