package test

import (
	"context"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	// rebaserContract "github.com/thunderhead-labs/mls/contracts/rebaser"
	mlsContract "github.com/thunderhead-labs/mls/contracts/mls"
	mTypes "github.com/thunderhead-labs/mls/types"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	// "github.com/ethereum/go-ethereum/crypto"
)

// InitializeTestContracts initializes the MLS and Rebaser contracts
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
	auth, err := bind.NewKeyedTransactorWithChainID(TestKey, ChainID)
	if err != nil {
		return common.Address{}, common.Address{}, err
	}

	mlsAddress, tx, contract, err := mlsContract.DeployMLS(auth, client)
	if err != nil {
		return common.Address{}, common.Address{}, err
	}

	_, err = bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		return common.Address{}, common.Address{}, err
	}

	tx, err = contract.Initialize(auth, "mls", "mls", 18)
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

// Creates a private network, testing directory, a database, and a new MLS instance
func CreateTestMLS(t *testing.T, testingDir string) (*mTypes.MLS, error) {
	config, err := SetupTestMLSEnvironment(context.Background(), testingDir)
	if err != nil {
		return nil, err
	}

	logger := NewTestLogger(t)
	rebaser := NewRebaser(nil, &RebaserConfig{})

	mls := mTypes.NewMLS(context.Background(), config, logger, nil, nil, nil, rebaser)
	if err != nil {
		return nil, err
	}

	rebaser.MLS = mls

	return mls, nil
}

// SetupTestMLS sets up the environment to create an MLS (geth node, initialize contracts, create a database)
func SetupTestMLSEnvironment(ctx context.Context, testingDir string) (*mTypes.MLSConfig, error) {
	mlsConfig := mTypes.MLSConfig{
		DBPath:             "",
		MLSAddress:         "",
		RebaserAddress:     "",
		RebaserPK:          "",
		PrimaryNode:        "",
		SecondaryNode:      "",
		RewardShare:        0,
		EVMReorgProtection: 0,
		RebaseInterval:     1, // rebase every block
		ChainID:            12345,
	}

	// delete the testing directory if it exists
	if _, err := os.Stat(testingDir); !os.IsNotExist(err) {
		err = os.RemoveAll(testingDir)
		if err != nil {
			return nil, err
		}
	}

	// make the TempDir (make sure the path exists)
	err := os.MkdirAll(testingDir, os.ModePerm)
	if err != nil {
		return nil, err
	}

	dbPath := filepath.Join(testingDir, "mls.db")

	client, err := GetTestClient(testingDir)

	MLSAddress, RebaserAddress, err := InitializeTestContracts(client)
	if err != nil {
		return nil, err
	}

	mlsConfig.MLSAddress = MLSAddress.Hex()
	mlsConfig.RebaserAddress = RebaserAddress.Hex()
	mlsConfig.RebaserPK = "0x" + hex.EncodeToString(TestKey.D.Bytes())
	mlsConfig.DBPath = dbPath
	mlsConfig.PrimaryNode = filepath.Join(testingDir, "geth.ipc")

	return &mlsConfig, nil
}
