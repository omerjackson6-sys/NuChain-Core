package cli

import (
	"strconv"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/spf13/cobra"

	"github.com/nuchain/nuchain/x/dao/types"
)

// GetQueryCmd returns the dao query commands.
func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dao",
		Short: "Query Nu token / DAO governance state",
		RunE:  client.ValidateCmd,
	}
	cmd.AddCommand(
		CmdQueryLock(),
		CmdQueryLocks(),
		CmdQueryProposal(),
		CmdQueryProposals(),
		CmdQueryVote(),
		CmdQueryParams(),
		CmdQueryStats(),
		CmdQueryTreasury(),
	)
	return cmd
}

// CmdQueryLock queries one token lock by id.
func CmdQueryLock() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lock <lock-id>",
		Short: "Show one token lock",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Lock(cmd.Context(), &types.QueryLockRequest{LockId: id})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp.Lock)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// CmdQueryLocks queries every lock owned by an address.
func CmdQueryLocks() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "locks <owner-address>",
		Short: "List an address's token locks",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Locks(cmd.Context(), &types.QueryLocksRequest{Owner: args[0]})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// CmdQueryProposal queries one proposal by id.
func CmdQueryProposal() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "proposal <proposal-id>",
		Short: "Show one proposal",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Proposal(cmd.Context(), &types.QueryProposalRequest{ProposalId: id})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp.Proposal)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// CmdQueryProposals lists all proposals.
func CmdQueryProposals() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "proposals",
		Short: "List all proposals",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Proposals(cmd.Context(), &types.QueryProposalsRequest{})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// CmdQueryVote queries one voter's vote on a proposal.
func CmdQueryVote() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vote <proposal-id> <voter-address>",
		Short: "Show one vote",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Vote(cmd.Context(), &types.QueryVoteRequest{ProposalId: id, Voter: args[1]})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp.Vote)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// CmdQueryParams queries the DAO module parameters.
func CmdQueryParams() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "params",
		Short: "Show the DAO parameters (mint rate, fee share, voting period)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Params(cmd.Context(), &types.QueryParamsRequest{})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp.Params)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// CmdQueryStats queries chain-wide DAO state.
func CmdQueryStats() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Show total minted, proposals, treasury and fee share",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Stats(cmd.Context(), &types.QueryStatsRequest{})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp.Stats)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// CmdQueryTreasury queries the DAO treasury balance.
func CmdQueryTreasury() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "treasury",
		Short: "Show the DAO treasury balance (unut)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Treasury(cmd.Context(), &types.QueryTreasuryRequest{})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}
