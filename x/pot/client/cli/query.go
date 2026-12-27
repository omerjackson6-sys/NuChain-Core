package cli

import (
	"strconv"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/spf13/cobra"

	"github.com/nuchain/nuchain/x/pot/types"
)

// GetQueryCmd returns the pot query commands.
func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pot",
		Short: "Query Proof of Thought state",
		RunE:  client.ValidateCmd,
	}
	cmd.AddCommand(
		CmdQueryTask(),
		CmdQueryTasks(),
		CmdQueryReceipt(),
		CmdQueryThinker(),
		CmdQueryStats(),
	)
	return cmd
}

// CmdQueryTask queries one task by id.
func CmdQueryTask() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "task <task-id>",
		Short: "Show one task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Task(cmd.Context(), &types.QueryTaskRequest{TaskId: args[0]})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp.Task)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// CmdQueryTasks lists all tasks.
func CmdQueryTasks() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tasks",
		Short: "List all tasks",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Tasks(cmd.Context(), &types.QueryTasksRequest{})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// CmdQueryReceipt queries one accepted receipt by thinker + nonce.
func CmdQueryReceipt() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "receipt <thinker-address> <nonce>",
		Short: "Show one accepted receipt",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			nonce, err := strconv.ParseInt(args[1], 10, 64)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Receipt(cmd.Context(), &types.QueryReceiptRequest{Thinker: args[0], Nonce: nonce})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp.Receipt)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// CmdQueryThinker queries a registered thinker's state.
func CmdQueryThinker() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "thinker <address>",
		Short: "Show a registered thinker's stake, nonce and receipt count",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			resp, err := types.NewQueryClient(cliCtx).Thinker(cmd.Context(), &types.QueryThinkerRequest{Address: args[0]})
			if err != nil {
				return err
			}
			return cliCtx.PrintProto(resp.Thinker)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// CmdQueryStats queries chain-wide Proof of Thought stats.
func CmdQueryStats() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Show total minted, receipts and cap",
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
