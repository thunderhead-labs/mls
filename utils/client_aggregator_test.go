package utils

import (
  "testing"
  "context"

  "github.com/ethereum/go-ethereum/ethclient"
)

var (
  _ = ClientInterface(&Client{})
)

func TestAggregator(t *testing.T) {
  t.Run("TestAggregatorCorrect", func(t *testing.T) {
    urls := []string{"https://polygon-rpc.com", "https://polygon-rpc.com", "https://rpc.ankr.com/eth"}

    clients := make([]*ethclient.Client, len(urls))
    for i, url := range urls {
      client, err := ethclient.Dial(url)
      if err != nil {
        t.Fatal(err)
      }

      clients[i] = client
    }

    aggregator := NewClientAggregator(clients)
    chainID, err := aggregator.ChainID(context.Background())
    if err != nil {
      t.Fatal(err)
    }

    if chainID.Int64() != 137 {
      t.Fatal("ChainID is not 137")
    }
  })
  t.Run("TestAggregatorIncorrect", func(t *testing.T) {
    urls := []string{"https://polygon-rpc.com", "https://rpc.ankr.com/eth"}

    clients := make([]*ethclient.Client, len(urls))
    for i, url := range urls {
      client, err := ethclient.Dial(url)
      if err != nil {
        t.Fatal(err)
      }

      clients[i] = client
    }

    aggregator := NewClientAggregator(clients)
    _, err := aggregator.ChainID(context.Background())
    if err == nil {
      t.Fatal("Should have errored")
    }
  })
}
