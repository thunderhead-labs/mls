package test 

import (
  "context"
  "os"
  "os/exec"
  _ "github.com/mattn/go-sqlite3"
  "fmt"
  "path/filepath"
  "math/big"
  "encoding/json"
  "encoding/hex"

  "github.com/ethereum/go-ethereum/crypto"
  "github.com/ethereum/go-ethereum/core"
  "github.com/ethereum/go-ethereum/params"
  "github.com/ethereum/go-ethereum/common"
)

var (
  rebaserKey, _ = crypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
  tempDir, _ = filepath.Abs("./.mls-tmp")
)

func MarshalGenesis(genesis *core.Genesis) ([]byte, error) {
  type acc struct {
    Balance string `json:"balance"`
  }

  type alloc map[common.Address]acc

  // create alloc
  a := make(alloc)
  for addr, account := range genesis.Alloc {
   a[addr] = acc{Balance: account.Balance.String()}
  }

  return json.MarshalIndent(&struct {
    Config     *params.ChainConfig `json:"config"`
    Difficulty string `json:"difficulty"`
    GasLimit   string `json:"gasLimit"`
    Alloc      alloc `json:"alloc"`
    ExtraData  string             `json:"extraData"`
  }{ genesis.Config, genesis.Difficulty.String(), fmt.Sprintf("%d", genesis.GasLimit), a, string(genesis.ExtraData)}, "", "  ")
}

// start a geth node for localnet
func StartTestGethNode(ctx context.Context) error {
  // delete directory
  os.RemoveAll(tempDir)

  err := os.MkdirAll(tempDir, 0755)

  genesis := core.Genesis{
    Config: &params.ChainConfig{
      ChainID:             big.NewInt(12345),
      HomesteadBlock:      big.NewInt(0),
      EIP150Block:         big.NewInt(0),
      EIP155Block:         big.NewInt(0),
      EIP158Block:         big.NewInt(0),
      ByzantiumBlock:      big.NewInt(0),
      ConstantinopleBlock: big.NewInt(0),
      PetersburgBlock:     big.NewInt(0),
      BerlinBlock:         big.NewInt(0),
      Clique:              &params.CliqueConfig{Period: 2, Epoch: 15000},
    },
    Difficulty:          big.NewInt(1),
    GasLimit:            8000000000000000000,
    ExtraData:           []byte(fmt.Sprintf("0x0000000000000000000000000000000000000000000000000000000000000000%s0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000", crypto.PubkeyToAddress(rebaserKey.PublicKey).Hex()[2:])),
    Alloc: core.GenesisAlloc{
      crypto.PubkeyToAddress(rebaserKey.PublicKey): {Balance: big.NewInt(1000000000000000000)},
    },
  }

  genesisBytes, err := MarshalGenesis(&genesis)
  genesisFilePath := filepath.Join(tempDir, "genesis.json")
  err = os.WriteFile(genesisFilePath, genesisBytes, 0644)
  if err != nil {
    return err
  }

  // create empty password file
  passwordFilePath := filepath.Join(tempDir, "password.txt")
  err = os.WriteFile(passwordFilePath, []byte(""), 0644)
  if err != nil {
    return err
  }

  k := hex.EncodeToString(crypto.FromECDSA(rebaserKey))
  privKeyFilePath := filepath.Join(tempDir, "privkey.txt")
  err = os.WriteFile(privKeyFilePath, []byte(k), 0644)
  if err != nil {
    return err
  }

  cmd := exec.Command("geth", "account", "import", privKeyFilePath, "--datadir", tempDir, "--password", passwordFilePath)
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr
  err = cmd.Run()
  if err != nil {
    return err
  }

  cmd = exec.Command("geth", "init", "--datadir", tempDir, genesisFilePath)
  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr
  err = cmd.Run()
  if err != nil {
    return err
  }

  cmd = exec.CommandContext(ctx, "geth", "--datadir", tempDir, "--networkid", "12345", "--unlock", crypto.PubkeyToAddress(rebaserKey.PublicKey).Hex(), "--mine", "--allow-insecure-unlock", "--password", passwordFilePath, "--rpc", "--rpcaddr", "0.0.0.0", "--rpcport", "8545", "--rpccorsdomain", "https://remix.ethereum.org")

  cmd.Stdout = os.Stdout
  cmd.Stderr = os.Stderr
  err = cmd.Start()
  if err != nil {
    return err
  }

  go func() {
    <-ctx.Done()
    os.RemoveAll(tempDir)
    cmd.Process.Kill()
  }()

  return nil
}
