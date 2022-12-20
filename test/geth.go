package test 

import (
  "path/filepath"
  "math/big"

  "github.com/ethereum/go-ethereum/crypto"
  "github.com/ethereum/go-ethereum/core"
  "github.com/ethereum/go-ethereum/params"
  "github.com/ethereum/go-ethereum/ethclient"
  "github.com/ethereum/go-ethereum/node"
  "github.com/ethereum/go-ethereum/eth"
  "github.com/ethereum/go-ethereum/eth/ethconfig"
  "github.com/ethereum/go-ethereum/consensus/ethash"
  "github.com/ethereum/go-ethereum/accounts/abi/bind"
)

var (
  RebaserKey, _ = crypto.HexToECDSA("0000000000000000000000000000000000000000000000000000000000000001")
  RebaserAddress = crypto.PubkeyToAddress(RebaserKey.PublicKey)
  TempDir, _ = filepath.Abs("./.mls-tmp")
  ChainID = big.NewInt(12345)
)

var genesis = &core.Genesis{
  Config: params.AllEthashProtocolChanges,
  Alloc: core.GenesisAlloc{
    RebaserAddress: {Balance: big.NewInt(1000000000000000000)},
  },
  BaseFee: big.NewInt(params.InitialBaseFee),
  GasLimit: 100000000,
  Difficulty: big.NewInt(1),
}

func GetTestAuth() (*bind.TransactOpts, error) {
  auth, err := bind.NewKeyedTransactorWithChainID(RebaserKey, ChainID)
  if err != nil {
    return nil, err
  }

  return auth, nil
}

func GetTestClient(testingDir string) (*ethclient.Client, error) {
  n, err := node.New(&node.Config{
    IPCPath: filepath.Join(testingDir, "geth.ipc"),
  })
  if err != nil {
    return nil, err
  }

  genesis.Config.ChainID = ChainID
  config := &ethconfig.Config{Genesis: genesis}
  config.Ethash.PowMode = ethash.ModeTest
  config.Miner.Etherbase = RebaserAddress

  ethservice, err := eth.New(n, config)
  if err != nil {
    return nil, err
  }

  // start the node without logs
  if err := n.Start(); err != nil {
    return nil, err
  }
  if err := ethservice.APIBackend.StartMining(1); err != nil {
    return nil, err
  }

  client, err := n.Attach()
  if err != nil {
    return nil, err
  }

  return ethclient.NewClient(client), nil
}
