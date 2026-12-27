package keeper

import (
	"context"
	"encoding/hex"
	"strings"

	"crypto/ed25519"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/nuchain/nuchain/x/pot/core"
	"github.com/nuchain/nuchain/x/pot/types"
)

// msgServer is the Proof of Thought message server.
type msgServer struct {
	Keeper
	types.UnimplementedMsgServer
}

// NewMsgServer returns a pot message server.
func NewMsgServer(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = msgServer{}

// RegisterThinker registers (or rotates) the caller's Ed25519
// public key, so their receipts can be verified on-chain.
func (s msgServer) RegisterThinker(goCtx context.Context, msg *types.MsgRegisterThinker) (*types.MsgRegisterThinkerResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	pub, err := hex.DecodeString(msg.PubkeyHex)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, types.ErrBadPubkey
	}
	th := s.Keeper.GetThinker(ctx, msg.Creator)
	if th == nil {
		th = &types.Thinker{Address: msg.Creator, NextNonce: 1}
	}
	th.PubkeyHex = msg.PubkeyHex
	s.Keeper.SetThinker(ctx, th)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"pot_register_thinker",
		sdk.NewAttribute("thinker", msg.Creator),
		sdk.NewAttribute("pubkey_hex", msg.PubkeyHex),
	))
	return &types.MsgRegisterThinkerResponse{}, nil
}

// SubmitTask posts a new task. The caller becomes the payer; a
// task with an empty payer is rejected (no payer, no mint).
func (s msgServer) SubmitTask(goCtx context.Context, msg *types.MsgSubmitTask) (*types.MsgSubmitTaskResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if msg.TaskId == "" {
		return nil, types.ErrUnknownTask
	}
	if s.Keeper.HasTask(ctx, msg.TaskId) {
		return nil, types.ErrTaskExists
	}
	if err := core.ValidateTaskInputs(msg.ModelId, msg.Inputs); err != nil {
		return nil, err
	}
	if msg.Reward < 1 || msg.Reward > types.StartRewardNu {
		return nil, types.ErrBadReward
	}
	task := &types.ThoughtTask{
		TaskId:  msg.TaskId,
		ModelId: msg.ModelId,
		Inputs:  msg.Inputs,
		Payer:   msg.Creator,
		Reward:  msg.Reward,
	}
	s.Keeper.SetTask(ctx, task)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"pot_submit_task",
		sdk.NewAttribute("task_id", msg.TaskId),
		sdk.NewAttribute("payer", msg.Creator),
		sdk.NewAttribute("model_id", msg.ModelId),
	))
	return &types.MsgSubmitTaskResponse{}, nil
}

// Stake moves coins from the caller into the module as thinker
// stake. The caller must be a registered thinker.
func (s msgServer) Stake(goCtx context.Context, msg *types.MsgStake) (*types.MsgStakeResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if msg.Amount <= 0 {
		return nil, types.ErrInsufficientStake
	}
	th := s.Keeper.GetThinker(ctx, msg.Creator)
	if th == nil {
		return nil, types.ErrUnknownThinker
	}
	addr, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}
	coins := sdk.NewCoins(sdk.NewCoin(types.Denom, math.NewInt(msg.Amount)))
	if err := s.Keeper.bankKeeper.SendCoinsFromAccountToModule(ctx, addr, types.ModuleName, coins); err != nil {
		return nil, err
	}
	th.Stake += msg.Amount
	s.Keeper.SetThinker(ctx, th)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"pot_stake",
		sdk.NewAttribute("thinker", msg.Creator),
		sdk.NewAttribute("amount_unu", coins.String()),
		sdk.NewAttribute("stake_unu", int64ToString(th.Stake)),
	))
	return &types.MsgStakeResponse{Stake: th.Stake}, nil
}

// SubmitReceipt verifies a signed Proof-of-Thought receipt and,
// on success, mints the task reward to the thinker. Verification
// runs the same checks as the prototype, in the same order: task
// exists and has a payer, model and FLOP count match, commitments
// match, output recomputes, signature verifies against the
// thinker's registered public key, nonce not reused. A fraudulent
// receipt (wrong output) slashes the thinker's stake.
func (s msgServer) SubmitReceipt(goCtx context.Context, msg *types.MsgSubmitReceipt) (*types.MsgSubmitReceiptResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	r := msg.Receipt
	if r == nil {
		return nil, types.ErrUnknownTask
	}
	if r.Thinker != msg.Creator {
		return nil, types.ErrThinkerMismatch
	}
	th := s.Keeper.GetThinker(ctx, msg.Creator)
	if th == nil {
		return nil, types.ErrUnknownThinker
	}
	_, _, slashUnu, minStakeUnu := s.Keeper.GetParams(ctx)
	if th.Stake < minStakeUnu {
		return nil, types.ErrInsufficientStake
	}
	task := s.Keeper.GetTask(ctx, r.TaskId)
	if task == nil {
		return nil, types.ErrUnknownTask
	}
	if r.Reward != task.Reward {
		return nil, types.ErrBadReward
	}
	if s.Keeper.HasReceipt(ctx, r.Thinker, r.Nonce) {
		return nil, types.ErrReplay
	}

	// Full verification against the registered public key.
	pubBytes, err := hex.DecodeString(th.PubkeyHex)
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		return nil, types.ErrNoPubkey
	}
	tasks := map[string]*core.ThoughtTask{task.TaskId: toCoreTask(task)}
	ok, reason := core.VerifyReceiptWithPubKey(toCoreReceipt(r), tasks, map[core.NonceKey]bool{}, ed25519.PublicKey(pubBytes))
	if !ok {
		// Fraud (wrong output) slashes the stake; other failures
		// just reject the receipt.
		if strings.HasPrefix(reason, "output wrong") {
			// Fraud is proven by recomputation: the signature and
			// commitments are valid, but the claimed output is not
			// what the model produces. Slash the stake — and RETURN
			// SUCCESS. Returning an error here rolls the slash back:
			// the SDK discards all state changes of a failed tx, so
			// a fraud receipt handled as an error is rejected but
			// never costs the thinker anything (found on the v2
			// chain Nov 30: fraud tx failed at height 72 with
			// "output wrong" and the stake stayed at 100 NU). The
			// receipt itself is NOT stored and no reward is minted.
			th.Stake -= slashUnu
			if th.Stake < 0 {
				th.Stake = 0
			}
			s.Keeper.SetThinker(ctx, th)
			ctx.EventManager().EmitEvent(sdk.NewEvent(
				"pot_slash",
				sdk.NewAttribute("thinker", r.Thinker),
				sdk.NewAttribute("reason", reason),
				sdk.NewAttribute("slash_unu", int64ToString(slashUnu)),
			))
			return &types.MsgSubmitReceiptResponse{}, nil
		}
		return nil, mapReasonToError(reason)
	}

	// Cap check before anything is applied.
	rewardUnu := r.Reward * types.UnuPerNu
	totalMinted := s.Keeper.GetTotalMinted(ctx)
	_, capNu, _, _ := s.Keeper.GetParams(ctx)
	if totalMinted+rewardUnu > capNu*types.UnuPerNu {
		return nil, types.ErrCapExceeded
	}

	// Mint the reward to the module account, then to the thinker.
	addr, err := sdk.AccAddressFromBech32(r.Thinker)
	if err != nil {
		return nil, err
	}
	rewardCoins := sdk.NewCoins(sdk.NewCoin(types.Denom, math.NewInt(rewardUnu)))
	if err := s.Keeper.bankKeeper.MintCoins(ctx, types.ModuleName, rewardCoins); err != nil {
		return nil, err
	}
	if err := s.Keeper.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, addr, rewardCoins); err != nil {
		return nil, err
	}

	// Mint the thinker's Nu token reward (mint = mint_per_flop x
	// FLOPs). This is the only ongoing token mint path. If the dao
	// keeper is not wired (nil), the token mint is skipped and the
	// coin reward still pays.
	if s.Keeper.daoKeeper != nil {
		if err := s.Keeper.daoKeeper.MintForWork(ctx, r.Thinker, r.Flops); err != nil {
			return nil, err
		}
	}

	// Record the accepted receipt and update state.
	s.Keeper.SetReceipt(ctx, r)
	s.Keeper.SetTotalMinted(ctx, totalMinted+rewardUnu)
	s.Keeper.SetReceiptCount(ctx, s.Keeper.GetReceiptCount(ctx)+1)
	th.ReceiptsCount++
	if r.Nonce >= th.NextNonce {
		th.NextNonce = r.Nonce + 1
	}
	s.Keeper.SetThinker(ctx, th)

	receiptHash := core.ReceiptHash(toCoreReceipt(r))
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"pot_submit_receipt",
		sdk.NewAttribute("thinker", r.Thinker),
		sdk.NewAttribute("task_id", r.TaskId),
		sdk.NewAttribute("nonce", int64ToString(r.Nonce)),
		sdk.NewAttribute("receipt_hash", receiptHash),
		sdk.NewAttribute("reward_unu", int64ToString(rewardUnu)),
		sdk.NewAttribute("output", int64ToString(r.Output)),
		sdk.NewAttribute("flops", int64ToString(r.Flops)),
	))
	return &types.MsgSubmitReceiptResponse{ReceiptHash: receiptHash, RewardUnu: rewardUnu}, nil
}

// mapReasonToError maps a core verification reason string to the
// matching typed error (keeps the reason in the wrapped message).
func mapReasonToError(reason string) error {
	switch {
	case strings.HasPrefix(reason, "unknown task"):
		return types.ErrUnknownTask
	case strings.HasPrefix(reason, "no payer"):
		return types.ErrNoPayer
	case strings.HasPrefix(reason, "model mismatch"):
		return types.ErrModelMismatch
	case strings.HasPrefix(reason, "flop count mismatch"):
		return types.ErrFlopMismatch
	case strings.HasPrefix(reason, "input commitment mismatch"):
		return types.ErrInputCommit
	case strings.HasPrefix(reason, "output commitment mismatch"):
		return types.ErrOutputCommit
	case strings.HasPrefix(reason, "bad signature"):
		return types.ErrBadSignature
	case strings.HasPrefix(reason, "legacy signature"):
		return types.ErrLegacySignature
	case strings.HasPrefix(reason, "nonce already used"):
		return types.ErrReplay
	default:
		return types.ErrWrongOutput
	}
}

func int64ToString(v int64) string {
	return math.NewInt(v).String()
}
