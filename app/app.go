// Package app wires the NuChain Cosmos SDK application: the
// built-in modules (auth, bank, staking, distribution, slashing,
// genutil, consensus, crisis, params) plus the custom Proof of
// Thought module (x/pot). Wiring is explicit (no depinject) so the
// whole app fits in one file.
package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	dbm "github.com/cosmos/cosmos-db"
	abci "github.com/cometbft/cometbft/abci/types"
	storetypes "cosmossdk.io/store/types"
	"cosmossdk.io/store/rootmulti"
	"cosmossdk.io/log"
	"cosmossdk.io/x/tx/signing"
	"github.com/cosmos/gogoproto/proto"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/codec/address"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/client/grpc/cmtservice"
	nodeservice "github.com/cosmos/cosmos-sdk/client/grpc/node"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/server"
	"github.com/cosmos/cosmos-sdk/server/api"
	"github.com/cosmos/cosmos-sdk/server/config"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
	"github.com/cosmos/cosmos-sdk/std"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/cosmos/cosmos-sdk/version"
	"github.com/cosmos/cosmos-sdk/x/auth"
	"github.com/cosmos/cosmos-sdk/x/auth/ante"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/auth/simulation"
	authtx "github.com/cosmos/cosmos-sdk/x/auth/tx"
	"github.com/cosmos/cosmos-sdk/x/bank"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/cosmos/cosmos-sdk/x/consensus"
	consensuskeeper "github.com/cosmos/cosmos-sdk/x/consensus/keeper"
	consensustypes "github.com/cosmos/cosmos-sdk/x/consensus/types"
	"github.com/cosmos/cosmos-sdk/x/crisis"
	crisiskeeper "github.com/cosmos/cosmos-sdk/x/crisis/keeper"
	crisistypes "github.com/cosmos/cosmos-sdk/x/crisis/types"
	distrkeeper "github.com/cosmos/cosmos-sdk/x/distribution/keeper"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	"github.com/cosmos/cosmos-sdk/x/distribution"
	"github.com/cosmos/cosmos-sdk/x/genutil"
	genutiltypes "github.com/cosmos/cosmos-sdk/x/genutil/types"
	"github.com/cosmos/cosmos-sdk/x/slashing"
	slashingkeeper "github.com/cosmos/cosmos-sdk/x/slashing/keeper"
	slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
	"github.com/cosmos/cosmos-sdk/x/staking"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	"github.com/nuchain/nuchain/x/pot"
	potkeeper "github.com/nuchain/nuchain/x/pot/keeper"
	pottypes "github.com/nuchain/nuchain/x/pot/types"
	"github.com/nuchain/nuchain/x/dao"
	daokeeper "github.com/nuchain/nuchain/x/dao/keeper"
	daotypes "github.com/nuchain/nuchain/x/dao/types"
)

// Name is the application name.
const Name = "nuchain"

// DefaultNodeHome is the default home directory for nuchaind.
var DefaultNodeHome = os.ExpandEnv("$HOME/.nuchaind")

// Module account permissions: which modules may mint/burn/stake.
var maccPerms = map[string][]string{
	authtypes.FeeCollectorName:     nil,
	distrtypes.ModuleName:          nil,
	stakingtypes.BondedPoolName:    {authtypes.Burner, authtypes.Staking},
	stakingtypes.NotBondedPoolName: {authtypes.Burner, authtypes.Staking},
	pottypes.ModuleName:            {authtypes.Minter},
	// The dao module mints Nu tokens: the one-time treasury
	// allocation and the work mint (mint = mint_per_flop x FLOPs).
	daotypes.ModuleName: {authtypes.Minter},
}

// EncodingConfig bundles the codec, amino and tx config.
type EncodingConfig struct {
	InterfaceRegistry codectypes.InterfaceRegistry
	Codec             codec.Codec
	TxConfig          client.TxConfig
	Amino             *codec.LegacyAmino
}

// MakeEncodingConfig builds the encoding config for the app.
func MakeEncodingConfig() EncodingConfig {
	amino := codec.NewLegacyAmino()
	// The interface registry needs real address codecs in its
	// signing context, or tx signing (e.g. gentx) fails with
	// "InterfaceRegistry requires a proper address codec".
	interfaceRegistry, err := codectypes.NewInterfaceRegistryWithOptions(codectypes.InterfaceRegistryOptions{
		ProtoFiles: proto.HybridResolver,
		SigningOptions: signing.Options{
			AddressCodec:          address.NewBech32Codec("nuchain"),
			ValidatorAddressCodec: address.NewBech32Codec("nuchainvaloper"),
		},
	})
	if err != nil {
		panic(err)
	}
	cdc := codec.NewProtoCodec(interfaceRegistry)
	txConfig := authtx.NewTxConfig(cdc, authtx.DefaultSignModes)

	encodingConfig := EncodingConfig{
		InterfaceRegistry: interfaceRegistry,
		Codec:             cdc,
		TxConfig:          txConfig,
		Amino:             amino,
	}
	// Register the standard types first, then every module.
	std.RegisterLegacyAminoCodec(encodingConfig.Amino)
	std.RegisterInterfaces(encodingConfig.InterfaceRegistry)
	ModuleBasics().RegisterLegacyAminoCodec(encodingConfig.Amino)
	ModuleBasics().RegisterInterfaces(encodingConfig.InterfaceRegistry)
	return encodingConfig
}

// ModuleBasics returns the basic manager for all modules (used by
// the CLI for genesis, keys and tx signing).
func ModuleBasics() module.BasicManager {
	return module.NewBasicManager(
		auth.AppModuleBasic{},
		bank.AppModuleBasic{},
		staking.AppModuleBasic{},
		distribution.AppModuleBasic{},
		slashing.AppModuleBasic{},
		crisis.AppModuleBasic{},
		genutil.NewAppModuleBasic(genutiltypes.DefaultMessageValidator),
		consensus.AppModuleBasic{},
		pot.AppModuleBasic{},
		dao.AppModuleBasic{},
	)
}

// App is the NuChain application.
type App struct {
	*baseapp.BaseApp

	legacyAmino       *codec.LegacyAmino
	appCodec          codec.Codec
	interfaceRegistry codectypes.InterfaceRegistry
	txConfig          client.TxConfig

	AccountKeeper         authkeeper.AccountKeeper
	BankKeeper            bankkeeper.Keeper
	StakingKeeper         *stakingkeeper.Keeper
	SlashingKeeper        slashingkeeper.Keeper
	DistrKeeper           distrkeeper.Keeper
	CrisisKeeper          *crisiskeeper.Keeper
	ConsensusParamsKeeper consensuskeeper.Keeper
	PotKeeper             potkeeper.Keeper
	DaoKeeper             daokeeper.Keeper

	mm           *module.Manager
	BasicManager module.BasicManager
}

// NewApp creates the NuChain application.
func NewApp(
	logger log.Logger, db dbm.DB, traceStore io.Writer, loadLatest bool,
	appOpts servertypes.AppOptions, baseAppOptions ...func(*baseapp.BaseApp),
) *App {
	encodingConfig := MakeEncodingConfig()
	appCodec := encodingConfig.Codec
	legacyAmino := encodingConfig.Amino
	interfaceRegistry := encodingConfig.InterfaceRegistry
	txConfig := encodingConfig.TxConfig

	bApp := baseapp.NewBaseApp(Name, logger, db, txConfig.TxDecoder(), baseAppOptions...)
	bApp.SetCommitMultiStoreTracer(traceStore)
	bApp.SetVersion(version.Version)
	bApp.SetInterfaceRegistry(interfaceRegistry)
	bApp.SetTxEncoder(txConfig.TxEncoder())
	// The dao store did not exist when the live chain started; the
	// loader adds it on first use (see daoStoreLoader below).
	bApp.SetStoreLoader(daoStoreLoader)

	keys := map[string]*storetypes.KVStoreKey{
		authtypes.StoreKey:      storetypes.NewKVStoreKey(authtypes.StoreKey),
		banktypes.StoreKey:      storetypes.NewKVStoreKey(banktypes.StoreKey),
		stakingtypes.StoreKey:   storetypes.NewKVStoreKey(stakingtypes.StoreKey),
		distrtypes.StoreKey:     storetypes.NewKVStoreKey(distrtypes.StoreKey),
		slashingtypes.StoreKey:  storetypes.NewKVStoreKey(slashingtypes.StoreKey),
		crisistypes.StoreKey:    storetypes.NewKVStoreKey(crisistypes.StoreKey),
		consensustypes.StoreKey: storetypes.NewKVStoreKey(consensustypes.StoreKey),
		pottypes.StoreKey:       storetypes.NewKVStoreKey(pottypes.StoreKey),
		daotypes.StoreKey:       storetypes.NewKVStoreKey(daotypes.StoreKey),
	}
	// NOTE: the legacy x/params store is deliberately NOT mounted.
	// In SDK v0.50 the params subspaces are used solely for migration
	// of x/params-managed parameters, so the store is never written to
	// at genesis or during normal operation. An IAVL tree that never
	// receives a write has no versions at all, and LoadLatestVersion /
	// CacheMultiStoreWithVersion then fail with "version does not
	// exist" for every query (and a restart would panic). The built-in
	// modules get nil subspaces instead; the Migrator only stores the
	// value and never dereferences it unless a migration runs.
	tkeys := map[string]*storetypes.TransientStoreKey{}

	app := &App{
		BaseApp:           bApp,
		legacyAmino:       legacyAmino,
		appCodec:          appCodec,
		interfaceRegistry: interfaceRegistry,
		txConfig:          txConfig,
	}
	// Mount all stores.
	storeKeys := make([]storetypes.StoreKey, 0, len(keys)+len(tkeys))
	for _, k := range keys {
		storeKeys = append(storeKeys, k)
	}
	for _, k := range tkeys {
		storeKeys = append(storeKeys, k)
	}
	app.MountStores(storeKeys...)

	// The gov module is not wired in this dev app; its module
	// address is the authority for module params.
	govModuleAddr := authtypes.NewModuleAddress("gov").String()

	// Account keeper.
	app.AccountKeeper = authkeeper.NewAccountKeeper(
		appCodec, runtime.NewKVStoreService(keys[authtypes.StoreKey]),
		authtypes.ProtoBaseAccount, maccPerms,
		address.NewBech32Codec("nuchain"), "nuchain", govModuleAddr,
	)

	// Bank keeper. All module accounts are blocked from receiving
	// plain sends (module-to-module moves use the module APIs).
	blockedAddrs := make(map[string]bool)
	for moduleName := range maccPerms {
		blockedAddrs[authtypes.NewModuleAddress(moduleName).String()] = true
	}
	app.BankKeeper = bankkeeper.NewBaseKeeper(
		appCodec, runtime.NewKVStoreService(keys[banktypes.StoreKey]),
		app.AccountKeeper, blockedAddrs, govModuleAddr, logger,
	)

	// Staking keeper.
	app.StakingKeeper = stakingkeeper.NewKeeper(
		appCodec, runtime.NewKVStoreService(keys[stakingtypes.StoreKey]),
		app.AccountKeeper, app.BankKeeper, govModuleAddr,
		address.NewBech32Codec("nuchainvaloper"),
		address.NewBech32Codec("nuchainvalcons"),
	)

	// Distribution keeper.
	app.DistrKeeper = distrkeeper.NewKeeper(
		appCodec, runtime.NewKVStoreService(keys[distrtypes.StoreKey]),
		app.AccountKeeper, app.BankKeeper, app.StakingKeeper,
		authtypes.FeeCollectorName, govModuleAddr,
	)

	// Slashing keeper.
	app.SlashingKeeper = slashingkeeper.NewKeeper(
		appCodec, legacyAmino, runtime.NewKVStoreService(keys[slashingtypes.StoreKey]),
		app.StakingKeeper, govModuleAddr,
	)

	// Crisis keeper (invariant checks skipped at genesis).
	app.CrisisKeeper = crisiskeeper.NewKeeper(
		appCodec, runtime.NewKVStoreService(keys[crisistypes.StoreKey]),
		10, app.BankKeeper, authtypes.FeeCollectorName, govModuleAddr,
		address.NewBech32Codec("nuchain"),
	)

	// Consensus params keeper. Its params store is also the
	// BaseApp's params store (used during the handshake to store
	// the chain's consensus params).
	app.ConsensusParamsKeeper = consensuskeeper.NewKeeper(
		appCodec, runtime.NewKVStoreService(keys[consensustypes.StoreKey]),
		govModuleAddr, runtime.EventService{},
	)
	bApp.SetParamStore(app.ConsensusParamsKeeper.ParamsStore)

	// DAO keeper. Built before the pot keeper: pot needs the dao
	// keeper for the work mint, and the dao keeper gets the pot
	// keeper wired in afterwards (SetPotKeeper) for the fee share.
	app.DaoKeeper = daokeeper.NewKeeper(
		appCodec, runtime.NewKVStoreService(keys[daotypes.StoreKey]), app.BankKeeper, nil,
	)

	// Proof of Thought keeper.
	app.PotKeeper = potkeeper.NewKeeper(
		appCodec, runtime.NewKVStoreService(keys[pottypes.StoreKey]), app.BankKeeper, app.DaoKeeper,
	)
	app.DaoKeeper.SetPotKeeper(app.PotKeeper)

	// Staking hooks: distribution + slashing react to validator
	// changes.
	app.StakingKeeper.SetHooks(
		stakingtypes.NewMultiStakingHooks(app.DistrKeeper.Hooks(), app.SlashingKeeper.Hooks()),
	)

	// Module manager.
	app.BasicManager = ModuleBasics()
	app.mm = module.NewManager(
		auth.NewAppModule(appCodec, app.AccountKeeper, simulation.RandomGenesisAccounts, nil),
		bank.NewAppModule(appCodec, app.BankKeeper, app.AccountKeeper, nil),
		staking.NewAppModule(appCodec, app.StakingKeeper, app.AccountKeeper, app.BankKeeper, nil),
		distribution.NewAppModule(appCodec, app.DistrKeeper, app.AccountKeeper, app.BankKeeper, app.StakingKeeper, nil),
		slashing.NewAppModule(appCodec, app.SlashingKeeper, app.AccountKeeper, app.BankKeeper, app.StakingKeeper, nil, interfaceRegistry),
		crisis.NewAppModule(app.CrisisKeeper, true, nil),
		genutil.NewAppModule(app.AccountKeeper, app.StakingKeeper, app, app.txConfig),
		consensus.NewAppModule(appCodec, app.ConsensusParamsKeeper),
		pot.NewAppModule(app.PotKeeper),
		dao.NewAppModule(app.DaoKeeper),
	)

	// Module ordering. BeginBlock: distribution (rewards), slashing,
	// staking (validator updates), then the rest. EndBlock: staking,
	// crisis (invariants), then the rest. InitGenesis: auth first
	// (accounts exist before balances), staking last-ish so the
	// validator set is built from gentxs.
	app.mm.SetOrderBeginBlockers(
		distrtypes.ModuleName, slashingtypes.ModuleName, stakingtypes.ModuleName,
		authtypes.ModuleName, banktypes.ModuleName, crisistypes.ModuleName,
		genutiltypes.ModuleName, consensustypes.ModuleName, pottypes.ModuleName,
		daotypes.ModuleName,
	)
	app.mm.SetOrderEndBlockers(
		stakingtypes.ModuleName, crisistypes.ModuleName,
		authtypes.ModuleName, banktypes.ModuleName, distrtypes.ModuleName,
		slashingtypes.ModuleName, genutiltypes.ModuleName, consensustypes.ModuleName,
		pottypes.ModuleName, daotypes.ModuleName,
	)
	app.mm.SetOrderInitGenesis(
		authtypes.ModuleName, banktypes.ModuleName, distrtypes.ModuleName,
		stakingtypes.ModuleName, slashingtypes.ModuleName, crisistypes.ModuleName,
		genutiltypes.ModuleName, consensustypes.ModuleName, pottypes.ModuleName,
		daotypes.ModuleName,
	)
	app.mm.SetOrderExportGenesis(
		authtypes.ModuleName, banktypes.ModuleName, distrtypes.ModuleName,
		stakingtypes.ModuleName, slashingtypes.ModuleName, crisistypes.ModuleName,
		genutiltypes.ModuleName, consensustypes.ModuleName, pottypes.ModuleName,
		daotypes.ModuleName,
	)

	// Register the module manager's services and invariants.
	if err := app.mm.RegisterServices(module.NewConfigurator(appCodec, app.MsgServiceRouter(), app.GRPCQueryRouter())); err != nil {
		panic(fmt.Sprintf("failed to register module services: %v", err))
	}
	app.mm.RegisterInvariants(app.CrisisKeeper)

	// Ante handler: standard auth ante handler (sequence, signature,
	// fee deduction). No fee grant module in this dev app.
	anteHandler, err := ante.NewAnteHandler(ante.HandlerOptions{
		AccountKeeper:   app.AccountKeeper,
		BankKeeper:      app.BankKeeper,
		SignModeHandler: txConfig.SignModeHandler(),
	})
	if err != nil {
		panic(fmt.Sprintf("failed to create ante handler: %v", err))
	}
	app.SetAnteHandler(anteHandler)

	// ABCI handlers from the module manager.
	app.SetInitChainer(func(ctx sdk.Context, req *abci.RequestInitChain) (*abci.ResponseInitChain, error) {
		var genesisState map[string]json.RawMessage
		if err := json.Unmarshal(req.AppStateBytes, &genesisState); err != nil {
			panic(err)
		}
		return app.mm.InitGenesis(ctx, appCodec, genesisState)
	})
	app.SetBeginBlocker(func(ctx sdk.Context) (sdk.BeginBlock, error) {
		return app.mm.BeginBlock(ctx)
	})
	app.SetEndBlocker(func(ctx sdk.Context) (sdk.EndBlock, error) {
		return app.mm.EndBlock(ctx)
	})

	// Mount the stores and load the latest version if requested.
	if loadLatest {
		if err := app.LoadLatestVersion(); err != nil {
			panic(fmt.Sprintf("failed to load latest version: %v", err))
		}
	}

	return app
}

// AppCodec returns the app codec.
func (app *App) AppCodec() codec.Codec { return app.appCodec }

// InterfaceRegistry returns the interface registry.
func (app *App) InterfaceRegistry() codectypes.InterfaceRegistry {
	return app.interfaceRegistry
}

// TxConfig returns the tx config.
func (app *App) TxConfig() client.TxConfig { return app.txConfig }

// LegacyAmino returns the legacy amino codec.
func (app *App) LegacyAmino() *codec.LegacyAmino { return app.legacyAmino }

// ModuleManager returns the module manager.
func (app *App) ModuleManager() *module.Manager { return app.mm }

// ExportAppStateAndValidators exports the app state (used by the
// `export` command).
func (app *App) ExportAppStateAndValidators(
	forZeroHeight bool, jailAllowedAddrs []string, modulesToExport []string,
) (servertypes.ExportedApp, error) {
	ctx := app.NewContext(true)
	if forZeroHeight {
		// Prepare for a zero-height export: nothing special needed
		// for this dev app beyond the standard path.
	}
	genesisState, err := app.mm.ExportGenesisForModules(ctx, app.appCodec, modulesToExport)
	if err != nil {
		return servertypes.ExportedApp{}, err
	}
	appState, err := json.MarshalIndent(genesisState, "", "  ")
	if err != nil {
		return servertypes.ExportedApp{}, err
	}
	validators, err := staking.WriteValidators(ctx, app.StakingKeeper)
	if err != nil {
		return servertypes.ExportedApp{}, err
	}
	return servertypes.ExportedApp{
		AppState:        appState,
		Validators:      validators,
		Height:          ctx.BlockHeight(),
		ConsensusParams: app.GetConsensusParams(ctx),
	}, nil
}

// DefaultGenesis returns the default genesis state for the app.
func (app *App) DefaultGenesis() map[string]json.RawMessage {
	return app.BasicManager.DefaultGenesis(app.appCodec)
}

// RegisterAPIRoutes registers the API (REST/gRPC-gateway) routes.
func (app *App) RegisterAPIRoutes(apiSvr *api.Server, _ config.APIConfig) {
	clientCtx := apiSvr.ClientCtx
	// Register new tx routes from grpc-gateway.
	authtx.RegisterGRPCGatewayRoutes(clientCtx, apiSvr.GRPCGatewayRouter)
	// Register CometBFT query routes from grpc-gateway.
	cmtservice.RegisterGRPCGatewayRoutes(clientCtx, apiSvr.GRPCGatewayRouter)
	// Register node gRPC service for grpc-gateway.
	nodeservice.RegisterGRPCGatewayRoutes(clientCtx, apiSvr.GRPCGatewayRouter)
	// Register grpc-gateway routes for all modules.
	app.BasicManager.RegisterGRPCGatewayRoutes(clientCtx, apiSvr.GRPCGatewayRouter)
}

// RegisterTxService registers the gRPC tx service.
func (app *App) RegisterTxService(clientCtx client.Context) {
	authtx.RegisterTxService(app.GRPCQueryRouter(), clientCtx, app.Simulate, app.interfaceRegistry)
}

// RegisterTendermintService registers the gRPC CometBFT service.
func (app *App) RegisterTendermintService(clientCtx client.Context) {
	cmtApp := server.NewCometABCIWrapper(app)
	cmtservice.RegisterTendermintService(
		clientCtx,
		app.GRPCQueryRouter(),
		app.interfaceRegistry,
		cmtApp.Query,
	)
}

// RegisterNodeService registers the node gRPC service.
func (app *App) RegisterNodeService(clientCtx client.Context, cfg config.Config) {
	nodeservice.RegisterNodeService(clientCtx, app.GRPCQueryRouter(), cfg)
}

// daoStoreLoader loads the latest version, adding the dao store on
// first use. The live chain predates the dao module, so its commit
// info has no dao store; a plain LoadLatestVersion fails there with
// "version of store dao mismatch root store's version ... new
// stores should be added using StoreUpgrades". Once the dao store
// exists in the commit info, plain loading is used, so restarts
// after the upgrade take the normal path.
func daoStoreLoader(ms storetypes.CommitMultiStore) error {
	ver := ms.LatestVersion()
	if ver == 0 {
		return ms.LoadLatestVersion()
	}
	if rs, ok := ms.(*rootmulti.Store); ok {
		if cInfo, err := rs.GetCommitInfo(ver); err == nil {
			for _, si := range cInfo.StoreInfos {
				if si.Name == daotypes.StoreKey {
					return ms.LoadLatestVersion()
				}
			}
		}
	}
	return ms.LoadLatestVersionAndUpgrade(&storetypes.StoreUpgrades{Added: []string{daotypes.StoreKey}})
}
