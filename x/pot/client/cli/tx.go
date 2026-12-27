package cli

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/spf13/cobra"

	"github.com/nuchain/nuchain/x/pot/core"
	"github.com/nuchain/nuchain/x/pot/types"
)

// GetTxCmd returns the pot transaction commands.
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pot",
		Short: "Proof of Thought transactions",
		RunE:  client.ValidateCmd,
	}
	cmd.AddCommand(
		CmdRegisterThinker(),
		CmdSubmitTask(),
		CmdSubmitReceipt(),
		CmdStake(),
		CmdThink(),
	)
	return cmd
}

// CmdRegisterThinker registers the caller's Ed25519 public key.
// The key is generated once with crypto/rand and stored in a file
// under the node's home directory (<home>/thinker-keys/<name>.key);
// it is loaded from that file on every later use. Nothing is
// derived from the thinker name.
func CmdRegisterThinker() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "register-thinker --thinker <name>",
		Short: "Register your Ed25519 public key as a thinker",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _ := cmd.Flags().GetString("thinker")
			if name == "" {
				return fmt.Errorf("--thinker name is required")
			}
			cliCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			priv, err := core.LoadOrCreateThinkerKey(cliCtx.HomeDir, name)
			if err != nil {
				return err
			}
			msg := &types.MsgRegisterThinker{
				Creator:   cliCtx.GetFromAddress().String(),
				PubkeyHex: core.PublicKeyHexForKey(priv),
			}
			txf, err := tx.NewFactoryCLI(cliCtx, cmd.Flags())
			if err != nil {
				return err
			}
			return tx.GenerateOrBroadcastTxWithFactory(cliCtx, txf, msg)
		},
	}
	cmd.Flags().String("thinker", "", "Thinker name (key stored in <home>/thinker-keys/<name>.key, e.g. Ada)")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

// CmdSubmitTask posts a new task (the caller becomes the payer).
func CmdSubmitTask() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "submit-task <task-id> <model-id> <inputs...> --reward <nu>",
		Short: "Post a task a payer has paid for",
		Args:  cobra.MinimumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			inputs := make([]int64, 0, len(args)-2)
			for _, s := range args[2:] {
				v, err := strconv.ParseInt(s, 10, 64)
				if err != nil {
					return fmt.Errorf("input %q is not an integer: %w", s, err)
				}
				inputs = append(inputs, v)
			}
			reward, _ := cmd.Flags().GetInt64("reward")
			msg := &types.MsgSubmitTask{
				Creator: cliCtx.GetFromAddress().String(),
				TaskId:  args[0],
				ModelId: args[1],
				Inputs:  inputs,
				Reward:  reward,
			}
			txf, err := tx.NewFactoryCLI(cliCtx, cmd.Flags())
			if err != nil {
				return err
			}
			return tx.GenerateOrBroadcastTxWithFactory(cliCtx, txf, msg)
		},
	}
	cmd.Flags().Int64("reward", 10, "Reward in $NU (1..10)")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

// CmdSubmitReceipt submits a pre-built signed receipt (JSON on the
// command line). Most users want `think` instead, which builds the
// receipt by running the model.
func CmdSubmitReceipt() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "submit-receipt <receipt-json>",
		Short: "Submit a signed Proof-of-Thought receipt (JSON)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			// Receipt JSON uses the core's canonical field names.
			receipt, err := parseReceiptJSON(args[0])
			if err != nil {
				return err
			}
			msg := &types.MsgSubmitReceipt{
				Creator: cliCtx.GetFromAddress().String(),
				Receipt: receipt,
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

// CmdStake stakes coins as thinker stake.
func CmdStake() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stake <amount-unu>",
		Short: "Stake unu as a thinker (100 $NU minimum to submit receipts)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cliCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			amount, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("amount %q is not an integer: %w", args[0], err)
			}
			msg := &types.MsgStake{
				Creator: cliCtx.GetFromAddress().String(),
				Amount:  amount,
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

// CmdThink runs the model on a task, signs the receipt with the
// thinker's runtime key (loaded from <home>/thinker-keys/<name>.key),
// and submits it. This is the thinker client: the model runs
// locally, the receipt is signed locally, and the chain only
// verifies.
func CmdThink() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "think <task-id> --thinker <name>",
		Short: "Run the model on a task and submit the signed receipt",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _ := cmd.Flags().GetString("thinker")
			if name == "" {
				return fmt.Errorf("--thinker name is required")
			}
			cliCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			priv, err := core.LoadOrCreateThinkerKey(cliCtx.HomeDir, name)
			if err != nil {
				return err
			}
			from := cliCtx.GetFromAddress()
			queryClient := types.NewQueryClient(cliCtx)

			// The thinker must be registered (pubkey on-chain).
			th, err := queryClient.Thinker(cmd.Context(), &types.QueryThinkerRequest{Address: from.String()})
			if err != nil {
				return fmt.Errorf("thinker %s is not registered (run: tx pot register-thinker --thinker %s): %w", from, name, err)
			}
			// The registered pubkey must be the one in this
			// thinker's key file, or the signature will not verify.
			if !strings.EqualFold(th.Thinker.PubkeyHex, core.PublicKeyHexForKey(priv)) {
				return fmt.Errorf("registered pubkey for %s does not match the key in <home>/thinker-keys/%s.key", from, name)
			}

			// Fetch the task and run the model.
			taskResp, err := queryClient.Task(cmd.Context(), &types.QueryTaskRequest{TaskId: args[0]})
			if err != nil {
				return fmt.Errorf("task %q not found: %w", args[0], err)
			}
			task := &core.ThoughtTask{
				TaskID:  taskResp.Task.TaskId,
				ModelID: taskResp.Task.ModelId,
				Inputs:  taskResp.Task.Inputs,
				Payer:   taskResp.Task.Payer,
				Reward:  taskResp.Task.Reward,
			}
			node := core.NewThinkerWithKey(from.String(), priv, 0)
			node.SetNonce(th.Thinker.NextNonce - 1)
			receipt, err := node.Think(task)
			if err != nil {
				return err
			}
			fmt.Printf("thought %s: output %d, %d FLOPs, nonce %d\n", task.TaskID, receipt.Output, receipt.Flops, receipt.Nonce)

			msg := &types.MsgSubmitReceipt{
				Creator: from.String(),
				Receipt: &types.Receipt{
					TaskId:       receipt.TaskID,
					ModelId:      receipt.ModelID,
					InputCommit:  receipt.InputCommit,
					OutputCommit: receipt.OutputCommit,
					Output:       receipt.Output,
					Thinker:      receipt.Thinker,
					Nonce:        receipt.Nonce,
					Payer:        receipt.Payer,
					Reward:       receipt.Reward,
					Flops:        receipt.Flops,
					Signature:    receipt.Signature,
				},
			}
			txf, err := tx.NewFactoryCLI(cliCtx, cmd.Flags())
			if err != nil {
				return err
			}
			return tx.GenerateOrBroadcastTxWithFactory(cliCtx, txf, msg)
		},
	}
	cmd.Flags().String("thinker", "", "Thinker name (key stored in <home>/thinker-keys/<name>.key, e.g. Ada)")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

// parseReceiptJSON parses a receipt from JSON. Field names follow
// the core receipt (task_id, model_id, ...). Hex signature as a
// string.
func parseReceiptJSON(s string) (*types.Receipt, error) {
	var r struct {
		TaskID       string `json:"task_id"`
		ModelID      string `json:"model_id"`
		InputCommit  string `json:"input_commit"`
		OutputCommit string `json:"output_commit"`
		Output       int64  `json:"output"`
		Thinker      string `json:"thinker"`
		Nonce        int64  `json:"nonce"`
		Payer        string `json:"payer"`
		Reward       int64  `json:"reward"`
		Flops        int64  `json:"flops"`
		Signature    string `json:"signature"`
	}
	// Accept both the canonical JSON and the proto JSON field
	// names by decoding into a map first if needed; the struct
	// above uses the canonical (snake_case) names.
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		return nil, err
	}
	if _, err := hex.DecodeString(r.Signature); err != nil {
		return nil, fmt.Errorf("signature is not hex: %w", err)
	}
	return &types.Receipt{
		TaskId:       r.TaskID,
		ModelId:      r.ModelID,
		InputCommit:  r.InputCommit,
		OutputCommit: r.OutputCommit,
		Output:       r.Output,
		Thinker:      r.Thinker,
		Nonce:        r.Nonce,
		Payer:        r.Payer,
		Reward:       r.Reward,
		Flops:        r.Flops,
		Signature:    r.Signature,
	}, nil
}
