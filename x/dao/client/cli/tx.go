package cli

import (
	"fmt"
	"strconv"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/spf13/cobra"

	"github.com/nuchain/nuchain/x/dao/types"
)

// GetTxCmd returns the dao transaction commands.
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dao",
		Short: "Nu token / DAO governance transactions",
		RunE:  client.ValidateCmd,
	}
	cmd.AddCommand(
		CmdLockTokens(),
		CmdUnlockTokens(),
		CmdSubmitProposal(),
		CmdVote(),
	)
	return cmd
}

// CmdLockTokens locks Nu tokens for governance.
func CmdLockTokens() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lock-tokens <amount> <duration-days>",
		Short: "Lock Nu tokens for governance (durations: 1, 7, 30, 90, 365 days)",
		Long: `Lock Nu tokens for a chosen duration. Voting weight = locked
amount x duration multiplier (dev defaults: 1d=1x, 7d=2x, 30d=4x,
90d=6x, 365d=10x). Tokens are held by the dao module account and
released only after the lock expires.
Example: nuchaind tx dao lock-tokens 40000unut 30 --from validator`,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			coin, err := sdk.ParseCoinNormalized(args[0])
			if err != nil {
				return fmt.Errorf("invalid amount %q: %w (example: 40000unut)", args[0], err)
			}
			if coin.Denom != types.Denom {
				return fmt.Errorf("only %s can be locked, got %s", types.Denom, coin.Denom)
			}
			days, err := strconv.ParseInt(args[1], 10, 64)
			if err != nil {
				return err
			}
			msg := &types.MsgLockTokens{
				Creator:      cliCtx.GetFromAddress().String(),
				AmountUnut:   coin.Amount.Int64(),
				DurationDays: days,
			}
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

// CmdUnlockTokens releases a lock after its unlock time.
func CmdUnlockTokens() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unlock-tokens <lock-id>",
		Short: "Release a token lock after its unlock time",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return err
			}
			msg := &types.MsgUnlockTokens{
				Creator: cliCtx.GetFromAddress().String(),
				LockId:  id,
			}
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

// CmdSubmitProposal submits a text or param-change proposal.
func CmdSubmitProposal() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "submit-proposal --title <title> --description <desc> --kind <text|param_change>",
		Short: "Submit a DAO proposal",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			title, _ := cmd.Flags().GetString("title")
			description, _ := cmd.Flags().GetString("description")
			kind, _ := cmd.Flags().GetString("kind")
			paramKey, _ := cmd.Flags().GetString("param-key")
			paramValue, _ := cmd.Flags().GetString("param-value")
			msg := &types.MsgSubmitProposal{
				Creator:     cliCtx.GetFromAddress().String(),
				Title:       title,
				Description: description,
				Kind:        kind,
				ParamKey:    paramKey,
				ParamValue:  paramValue,
			}
			txf, err := tx.NewFactoryCLI(cliCtx, cmd.Flags())
			if err != nil {
				return err
			}
			return tx.GenerateOrBroadcastTxWithFactory(cliCtx, txf, msg)
		},
	}
	cmd.Flags().String("title", "", "Proposal title")
	cmd.Flags().String("description", "", "Proposal description")
	cmd.Flags().String("kind", "text", "Proposal kind: text or param_change")
	cmd.Flags().String("param-key", "", "Param-change proposals only: parameter key (mint_per_flop)")
	cmd.Flags().String("param-value", "", "Param-change proposals only: new value (integer)")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

// CmdVote casts a vote weighted by the voter's locked tokens.
func CmdVote() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vote <proposal-id> <yes|no|abstain>",
		Short: "Vote on a proposal with your locked-token weight",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return err
			}
			msg := &types.MsgVote{
				Creator:    cliCtx.GetFromAddress().String(),
				ProposalId: id,
				Choice:     args[1],
			}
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
