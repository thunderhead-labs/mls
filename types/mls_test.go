package types

import (
  "context"
  "database/sql"
  "testing"
  "os"
  "os/exec"
  _ "github.com/mattn/go-sqlite3"
  "time"
  "fmt"
  "path/filepath"

  "github.com/Mandala/go-log"

  rebaserContract "github.com/thunderhead-labs/mls/contracts/rebaser"
  mlsContract "github.com/thunderhead-labs/mls/contracts/mls"

  "github.com/ethereum/go-ethereum/accounts/abi/bind"
  "github.com/ethereum/go-ethereum/ethclient"
  "github.com/ethereum/go-ethereum/common"
  "github.com/ethereum/go-ethereum/crypto"
)

var (
  rebaserPK = "0000000000000000000000000000000000000000000000000000000000000001"
)

// start a geth node for localnet
func StartTestGethNode(ctx context.Context) error {
  // delete testing/geth and testing/keystore
  err := os.RemoveAll("testing/geth")
  if err != nil {
    return err
  }
  err = os.RemoveAll("testing/keystore")
  if err != nil {
    return err
  }

  cmd := exec.Command("geth", "account", "import", "testing/priv_key.txt", "--datadir", "testing", "--password", "testing/password.txt")
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr
  err = cmd.Run()
  if err != nil {
    return err
  }

  cmd = exec.Command("geth", "init", "--datadir", "testing", "testing/genesis.json")
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr
  err = cmd.Run()
  if err != nil {
    return err
  }

  cmd = exec.CommandContext(ctx, "geth", "--datadir", "testing", "--networkid", "12345", "--unlock", "0x7E5F4552091A69125d5DfCb7b8C2659029395Bdf", "--mine", "--allow-insecure-unlock", "--password", "testing/password.txt")
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr
  err = cmd.Start()
  if err != nil {
    return err
  }

  return nil
}

func InitializeTestContracts(backend *ethclient.Client) (*common.Address, *common.Address, error) {
  rebaserKey, err := crypto.HexToECDSA(rebaserPK)
  if err != nil {
    return nil, nil, err
  }
  // convert private key to an address
  rebaserAddress := crypto.PubkeyToAddress(rebaserKey.PublicKey)

  // get balance
  balance, err := backend.BalanceAt(context.Background(), rebaserAddress, nil)
  if err != nil {
    return nil, nil, err
  }
  // log balance 
  fmt.Println(rebaserAddress)
  fmt.Println("balance: ", balance)

  transactOpts := bind.NewKeyedTransactor(rebaserKey)
  transactOpts.GasLimit = 9000000

  // deploy the MLS contract
  MLSAddr, tx, _, err := mlsContract.DeployMLS(transactOpts, backend)
  RebaserAddr, tx, _, err := rebaserContract.DeployRebaser(transactOpts, backend, rebaserAddress, rebaserAddress, rebaserAddress)

  // wait for the transaction to be mined
  _, err = bind.WaitMined(context.Background(), backend, tx)
  if err != nil {
    return nil, nil, err
  }

  return &MLSAddr, &RebaserAddr, err
}

func CreateTestMLS() (*MLS, error) {
  ctx, cancel := context.WithCancel(context.Background())
  defer func() {
    fmt.Println("cancelling context")
    cancel()
  }()

  logger := log.New(os.Stderr)

  err := StartTestGethNode(ctx)
  if err != nil {
    return nil, err
  }

  // give time for the node to start
  time.Sleep(5 * time.Second)

  IPCPath, err := filepath.Abs("testing/geth.ipc")

  db, err := sql.Open("sqlite3", "testing.db")
  if err != nil {
    return nil, err
  }

  schema, err := os.ReadFile("../schema.sql")
  if err != nil {
    return nil, err
  }

  _, err = db.ExecContext(ctx, string(schema))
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

  if err != nil {
    return nil, err
  }

  config := &MLSConfig{
    MLSAddress: MLSAddress.Hex(),
    RebaserAddress: RebaserAddress.Hex(),
    RebaserPK: "0x0000000000000000000000000000000000000000000000000000000000000001",
    PrimaryNode: IPCPath,
    SecondaryNode: "",
    RewardShare: 0.5,
  }

  m := NewMLS(ctx, config, db, logger, nil, nil)

  return m, nil
}

func TestInitialize(t *testing.T) {
  m, err := CreateTestMLS()
  if err != nil {
    t.Fatal(err)
  }

  m.InitializeState()
}
