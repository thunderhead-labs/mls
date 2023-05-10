package types

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"time"

	mlsContract "github.com/thunderhead-labs/mls/contracts/mls"
	"github.com/thunderhead-labs/mls/utils"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/cheggaaa/pb/v3"

	cUtils "github.com/thunderhead-labs/common-go/utils"
)

const (
	maxLogRange = 100000
)

type MLSConfig struct {
	MLSAddress              string   `json:"mls_address"`               // address of the main MLS contract (YamV3 fork, ../contracts/MLS.sol)
	RebaserAddress          string   `json:"rebaser_address"`           // address of the Rebaser contract (../contracts/Rebaser.sol
	RebaserPK               string   `json:"rebaser_pk"`                // private key of the rebaser (for signing transactions)
	RPCNodes                []string `json:"rpc_nodes"`                 // list of RPC nodes to query EVM chain information
	RewardShare             float64  `json:"reward_share"`              // percentage of rewards to split
	EVMReorgProtection      int64    `json:"evm_reorg_protection"`      // number of blocks before head that will be used as the latest block
	OffchainReorgProtection int64    `json:"offchain_reorg_protection"` // reorg protection for the offchain chain
	RebaseInterval          int64    `json:"rebase_interval"`           // number of blocks between rebase events
	DBPath                  string   `json:"db_path"`                   // path to the database
	ChainID                 int64    `json:"chain_id"`                  // chain id of the EVM chain
}

// The primary type
type MLS struct {
	Config         *MLSConfig
	DB             *gorm.DB
	NodeAggregator *utils.Client
	MLSContract    *mlsContract.MLS
	Ctx            context.Context
	Logger         Logger
	Minter         Minter
	Burner         Burner
	Oracle         Oracle
	Rebaser        Rebaser
	RebaserKey     *ecdsa.PrivateKey
	CurrentTx      *gorm.DB
}

type State struct {
	gorm.Model
	Height int64 `gorm:"not null"`
	// both should be stored as strings to avoid precision loss
	PrevRebaseFactor utils.BigInt `gorm:"not null;type:string"`
	Underlying       utils.BigInt `gorm:"not null;type:string"`
	Epoch            int64        `gorm:"not null"`
}

// Create a new MLS instance
func NewMLS(ctx context.Context, config *MLSConfig, logger Logger, minter Minter, burner Burner, oracle Oracle, rebaser Rebaser) *MLS {
	logger.Info("Opening MLS database at " + config.DBPath)
	db, err := gorm.Open(sqlite.Open(config.DBPath), nil)
	if err != nil {
		logger.Fatal(err)
	}

	clients := make([]*ethclient.Client, len(config.RPCNodes))
	for i, url := range config.RPCNodes {
		client, err := ethclient.Dial(url)
		if err != nil {
			logger.Fatal(err)
		}

		clients[i] = client
	}

	nodeAggregator := utils.NewClientAggregator(clients)

	contractAddress := common.HexToAddress(config.MLSAddress)
	instance, err := mlsContract.NewMLS(contractAddress, nodeAggregator)
	if err != nil {
		logger.Fatal(err)
	}

	rebaserKey := crypto.ToECDSAUnsafe(common.FromHex(config.RebaserPK))

	return &MLS{
		Config:         config,
		DB:             db,
		NodeAggregator: nodeAggregator,
		MLSContract:    instance,
		Ctx:            ctx,
		Logger:         logger,
		Minter:         minter,
		Burner:         burner,
		Oracle:         oracle,
		Rebaser:        rebaser,
		RebaserKey:     rebaserKey,
	}
}

// if there is no state, initialize it from the current state of the MLSContract
func (m *MLS) InitializeState() {
	m.CurrentTx = m.DB.Begin()

	if err := m.CurrentTx.AutoMigrate(&State{}); err != nil {
		m.Logger.Fatal(err)
	}

	var count int64
	if err := m.CurrentTx.Model(&State{}).Count(&count).Error; err != nil {
		m.Logger.Fatal(err)
	}

	m.Logger.Info(fmt.Sprintf("Number of state objects: %d", count))
	if count == 1 {
		m.Logger.Info("State already initialized")
		if err := m.CurrentTx.Commit().Error; err != nil {
			m.Logger.Fatal(err)
		}
		return
	} else if count > 1 {
		m.Logger.Fatal("More than one state object found")
	}

	h, err := m.NodeAggregator.BlockNumber(m.Ctx)
	if err != nil {
		m.Logger.Fatal(err)
	}
	h = h - uint64(m.Config.EVMReorgProtection)

	// last rebase
	height := h - (h % uint64(m.Config.RebaseInterval))

	opts := &bind.CallOpts{
		BlockNumber: big.NewInt(int64(height)),
		From:        common.HexToAddress("0x0000000000000000000000000000000000000000"),
		Context:     m.Ctx,
	}

	prevRebaseFactor, err := m.MLSContract.YamsScalingFactor(opts)
	if err != nil {
		m.Logger.Fatal(err)
	}

	underlying, err := m.MLSContract.InitSupply(opts)
	if err != nil {
		m.Logger.Fatal(err)
	}

	var epoch *big.Int = big.NewInt(0)
	eventSignature := []byte("Rebase(uint256,uint256,uint256)")
	eventHash := crypto.Keccak256Hash(eventSignature)

	// get the last setRebase event
	contractAddress := common.HexToAddress(m.Config.MLSAddress)

	top := int64(height)
	bottom := int64(0)
	if (int64(height) - maxLogRange) > bottom {
		bottom = int64(height) - maxLogRange
	}

	for {
		m.Logger.Info(fmt.Sprintf("Searching for rebase events between %d and %d", bottom, top))
		query := ethereum.FilterQuery{
			FromBlock: big.NewInt(bottom + 1),
			ToBlock:   big.NewInt(top),
			Addresses: []common.Address{contractAddress},
			Topics: [][]common.Hash{
				{eventHash},
			},
		}

		logs, err := m.NodeAggregator.FilterLogs(m.Ctx, query)
		if err != nil {
			m.Logger.Fatal(err)
		}

		if len(logs) == 0 {
			m.Logger.Info("No logs found for this range")

			if bottom == 0 {
				m.Logger.Info("No rebase events found, initializing empty contract")
				break
			} else if bottom-maxLogRange < 0 {
				bottom = 0
				top -= maxLogRange
			} else {
				bottom -= maxLogRange
				top -= maxLogRange
			}

			continue
		} else {
			// get most recent rebase event
			log := logs[len(logs)-1]
			event, err := m.MLSContract.ParseRebase(log)
			if err != nil {
				m.Logger.Fatal(err)
			}

			epoch = event.Epoch

			break
		}
	}

	m.Logger.Info(fmt.Sprintf("Initializing state with epoch %s, prevRebaseFactor %s, underlying %s, height %d", epoch, prevRebaseFactor.String(), underlying.String(), height))

	state := State{
		Height:           int64(height),
		PrevRebaseFactor: utils.BigInt(*prevRebaseFactor),
		Underlying:       utils.BigInt(*underlying),
		Epoch:            epoch.Int64(),
	}

	if err := m.CurrentTx.Create(&state).Error; err != nil {
		m.Logger.Fatal(err)
	}

	if err := m.CurrentTx.Commit().Error; err != nil {
		m.Logger.Fatal(err)
	}
}

// main loop
func (m *MLS) Start() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9000"
	}

	portInt, err := strconv.Atoi(port)

	if err != nil {
		fmt.Printf("Error converting string to int: %s\n", err)
	} else {
		fmt.Printf("Converted integer: %d\n", port)
	}

	cUtils.RegisterMetricsCF()
	go cUtils.StartPromHTTPServer(portInt)
	go cUtils.MonitorHealthMetrics("mls")

	var state State
	m.DB.First(&state)

	underlying := big.Int(state.Underlying)
	prevRebaseFactor := big.Int(state.PrevRebaseFactor)

	m.Logger.Info(fmt.Sprintf("Starting MLS at epoch %d, prevRebaseFactor %s, underlying %s, height %d", state.Epoch, prevRebaseFactor.String(), underlying.String(), state.Height))

	height, err := m.NodeAggregator.BlockNumber(m.Ctx)
	if err != nil {
		m.Logger.Fatal(err)
	}

	s := int64(height) - m.Config.EVMReorgProtection
	// bar := progressbar.NewOptions(int((s + m.Config.RebaseInterval - s % m.Config.RebaseInterval) - s),
	// progressbar.OptionSetDescription("Waiting for next rebase..."),
	// )
	bar := pb.StartNew(int((s + m.Config.RebaseInterval - s%m.Config.RebaseInterval) - s))
	bar.SetWidth(100)

	dependencyFunc := cUtils.MeasureDependencyLatency("mls", func() error {
		p := height
		// get latest chain height
		height, err = m.NodeAggregator.BlockNumber(m.Ctx)
		if err != nil {
			m.Logger.Fatal(err)
		}

		bar.Add(int(height - p))

		// if the rebaser is behind it will do 5 rebases
		// targetHeight := state.Height + m.Config.RebaseInterval
		// m.Logger.Info(fmt.Sprintf("Current height: %d, Next rebase at %d", height, targetHeight + m.Config.EVMReorgProtection))
		// if targetHeight <= int64(height) - m.Config.EVMReorgProtection {
		// err := m.Rebase(uint64(targetHeight))
		// if err != nil {
		// m.Logger.Fatal(err)
		// }
		// state.Epoch += 1
		// state.Height = targetHeight
		// _, err = state.Update(m.Ctx, m.DB, boil.Infer())
		// if err != nil {
		// m.Logger.Fatal(err)
		// }
		// }

		// if the rebaser is behind it will only do the latest rebase
		safeHeight := int64(height) - m.Config.EVMReorgProtection
		if safeHeight%m.Config.RebaseInterval == 0 {
			bar.Finish()

			m.CurrentTx = m.DB.Begin()

			err = m.Rebaser.Rebase(uint64(safeHeight))
			if err != nil {
				m.Logger.Fatal(err)
			}

			if err := m.CurrentTx.First(&state).Error; err != nil {
				m.Logger.Fatal(err)
			}
			state.Height = safeHeight
			state.Epoch += 1
			if err := m.CurrentTx.Save(&state).Error; err != nil {
				m.Logger.Fatal(err)
			}

			if err := m.CurrentTx.Commit().Error; err != nil {
				m.Logger.Fatal(err)
			}

			m.Logger.Info("Waiting for next rebase...")
			bar = pb.StartNew(int(m.Config.RebaseInterval))
			bar.SetWidth(100)
		}

		time.Sleep(1 * time.Second)

		return nil
	})

	// start the minter
	for {
		err = dependencyFunc()
		if err != nil {
			println("Error in mls Start method:", err)
		}
	}
}
