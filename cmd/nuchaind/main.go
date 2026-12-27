// Command nuchaind is the NuChain node binary: a single-validator
// Cosmos SDK dev chain with Proof of Thought as a module.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	dbm "github.com/cosmos/cosmos-db"
	"cosmossdk.io/log"
	cmtcfg "github.com/cometbft/cometbft/config"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/config"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/keys"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/server"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	authcli "github.com/cosmos/cosmos-sdk/x/auth/client/cli"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	genutilcli "github.com/cosmos/cosmos-sdk/x/genutil/client/cli"
	stakingcli "github.com/cosmos/cosmos-sdk/x/staking/client/cli"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/spf13/cobra"

	"github.com/nuchain/nuchain/app"
	potcli "github.com/nuchain/nuchain/x/pot/client/cli"
	daocli "github.com/nuchain/nuchain/x/dao/client/cli"
)

func main() {
	// Bech32 prefixes for this chain. Set before anything else
	// touches addresses or keys.
	cfg := sdk.GetConfig()
	cfg.SetBech32PrefixForAccount("nuchain", "nuchainpub")
	cfg.SetBech32PrefixForValidator("nuchainvaloper", "nuchainvaloperpub")
	cfg.SetBech32PrefixForConsensusNode("nuchainvalcons", "nuchainvalconspub")
	cfg.Seal()

	encodingConfig := app.MakeEncodingConfig()

	// The client context every command reads (codec, tx config,
	// home dir, keyring). Built once here, refined from flags in
	// PersistentPreRunE.
	initClientCtx := client.Context{}.
		WithCodec(encodingConfig.Codec).
		WithInterfaceRegistry(encodingConfig.InterfaceRegistry).
		WithTxConfig(encodingConfig.TxConfig).
		WithLegacyAmino(encodingConfig.Amino).
		WithInput(os.Stdin).
		WithAccountRetriever(authtypes.AccountRetriever{}).
		WithBroadcastMode(flags.BroadcastSync).
		WithHomeDir(app.DefaultNodeHome).
		WithViper("NUCHAIN")

	rootCmd := &cobra.Command{
		Use:   "nuchaind",
		Short: "NuChain node — Cosmos SDK app with Proof of Thought",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// Set the default command outputs.
			cmd.SetOut(cmd.OutOrStdout())
			cmd.SetErr(cmd.ErrOrStderr())

			initClientCtx, err := client.ReadPersistentCommandFlags(initClientCtx, cmd.Flags())
			if err != nil {
				return err
			}
			initClientCtx, err = config.ReadFromClientConfig(initClientCtx)
			if err != nil {
				return err
			}
			if err := client.SetCmdClientContext(cmd, initClientCtx); err != nil {
				return err
			}

			// Intercept configs: read (or create) config.toml and
			// app.toml in the home dir, and build the server context
			// commands like init and start read from. This is what
			// picks up --minimum-gas-prices into app.toml.
			//
			// NOTE: server.InterceptConfigsPreRunHandler is NOT used
			// here: its SetCmdServerContext call never actually
			// stores the context on the command (it only copies into
			// an already-stored value), so GetServerContextFromCmd
			// later returns a fresh default context with no flags
			// bound and no config merged — and `start` then fails
			// validation with "set min gas price". Store the
			// context on the command ourselves.
			serverCtx, err := server.InterceptConfigsAndCreateContext(cmd, "", nil, cmtcfg.DefaultConfig())
			if err != nil {
				return err
			}
			logger, err := server.CreateSDKLogger(serverCtx, cmd.OutOrStdout())
			if err != nil {
				return err
			}
			serverCtx.Logger = logger.With(log.ModuleKey, "server")
			cmd.SetContext(context.WithValue(cmd.Context(), server.ServerContextKey, serverCtx))
			return nil
		},
	}
	rootCmd.PersistentFlags().String(flags.FlagHome, app.DefaultNodeHome, "directory for config and data")

	// Genesis and key management.
	rootCmd.AddCommand(
		genutilcli.InitCmd(app.ModuleBasics(), app.DefaultNodeHome),
		genutilcli.Commands(encodingConfig.TxConfig, app.ModuleBasics(), app.DefaultNodeHome),
		keys.Commands(),
	)

	// Transactions: bank send + pot + staking (create-validator is how
	// a second validator joins a live chain).
	txCmd := &cobra.Command{
		Use:   "tx",
		Short: "Transactions",
		RunE:  client.ValidateCmd,
	}
	bankTxCmd := &cobra.Command{
		Use:   "bank",
		Short: "Bank transactions",
		RunE:  client.ValidateCmd,
	}
	bankTxCmd.AddCommand(bankSendCmd())
	txCmd.AddCommand(bankTxCmd, potcli.GetTxCmd(), daocli.GetTxCmd(),
		stakingcli.NewTxCmd(address.NewBech32Codec("nuchainvaloper"), address.NewBech32Codec("nuchain")))
	rootCmd.AddCommand(txCmd)

	// Queries: bank balances + pot + dao + tx lookup + staking.
	// (v2 fix: the v1 CLI wired only bank/pot/dao, so `query tx`
	// and `query staking validators` failed with "unknown flag:
	// --node" and forced raw-RPC workarounds during verification.)
	queryCmd := &cobra.Command{
		Use:   "query",
		Short: "Queries",
		RunE:  client.ValidateCmd,
	}
	bankQueryCmd := &cobra.Command{
		Use:   "bank",
		Short: "Bank queries",
		RunE:  client.ValidateCmd,
	}
	bankQueryCmd.AddCommand(bankBalancesCmd())
	stakingQueryCmd := &cobra.Command{
		Use:   "staking",
		Short: "Staking queries",
		RunE:  client.ValidateCmd,
	}
	stakingQueryCmd.AddCommand(stakingValidatorsCmd())
	queryCmd.AddCommand(bankQueryCmd, potcli.GetQueryCmd(), daocli.GetQueryCmd(),
		authcli.QueryTxCmd(), authcli.QueryTxsByEventsCmd(), stakingQueryCmd)
	rootCmd.AddCommand(queryCmd)

	// Server commands: start, comet, export, version, rollback.
	server.AddCommands(rootCmd, app.DefaultNodeHome, newApp, exportApp, func(_ *cobra.Command) {})

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// newApp creates the application for the server commands.
func newApp(logger log.Logger, db dbm.DB, traceStore io.Writer, appOpts servertypes.AppOptions) servertypes.Application {
	baseAppOptions := server.DefaultBaseappOptions(appOpts)
	return app.NewApp(logger, db, traceStore, true, appOpts, baseAppOptions...)
}

// exportApp exports the application state.
func exportApp(logger log.Logger, db dbm.DB, traceStore io.Writer, height int64, forZeroHeight bool, jailAllowedAddrs []string, appOpts servertypes.AppOptions, modulesToExport []string) (servertypes.ExportedApp, error) {
	encCfg := app.MakeEncodingConfig()
	_ = encCfg
	nuchainApp := app.NewApp(logger, db, traceStore, height != -1, appOpts)
	return nuchainApp.ExportAppStateAndValidators(forZeroHeight, jailAllowedAddrs, modulesToExport)
}

// bankSendCmd sends coins from the --from account to an address.
func bankSendCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "send <to-address> <amount>",
		Short: "Send coins to an address (e.g. 1000000unu)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			to, err := sdk.AccAddressFromBech32(args[0])
			if err != nil {
				return err
			}
			amount, err := sdk.ParseCoinsNormalized(args[1])
			if err != nil {
				return err
			}
			msg := banktypes.NewMsgSend(cliCtx.GetFromAddress(), to, amount)
			txf, err := tx.NewFactoryCLI(cliCtx, cmd.Flags())
			if err != nil {
				return err
			}
			return tx.GenerateOrBroadcastTxWithFactory(cliCtx, txf, msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

// bankBalancesCmd queries all balances of an address.
func bankBalancesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "balances <address>",
		Short: "Show all balances of an address",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			resp, err := banktypes.NewQueryClient(cliCtx).AllBalances(cmd.Context(), &banktypes.QueryAllBalancesRequest{Address: args[0]})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// stakingValidatorsCmd lists the bonded validators and their
// voting power (operator tooling; the v1 CLI had no staking
// queries at all).
func stakingValidatorsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validators",
		Short: "Show all validators and their voting power",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			resp, err := stakingtypes.NewQueryClient(cliCtx).Validators(cmd.Context(), &stakingtypes.QueryValidatorsRequest{Pagination: &query.PageRequest{Limit: 100}})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}
