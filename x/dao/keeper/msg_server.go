package keeper

import (
	"context"
	"strconv"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/nuchain/nuchain/x/dao/types"
)

// msgServer is the DAO message server.
type msgServer struct {
	Keeper
	types.UnimplementedMsgServer
}

// NewMsgServer returns a dao message server.
func NewMsgServer(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = msgServer{}

// LockTokens locks Nu tokens for governance. The tokens move into
// the dao module account; voting weight is amount * multiplier.
func (s msgServer) LockTokens(goCtx context.Context, msg *types.MsgLockTokens) (*types.MsgLockTokensResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	multiplier, ok := types.LockMultipliers[msg.DurationDays]
	if !ok {
		return nil, types.ErrInvalidDuration
	}
	if msg.AmountUnut <= 0 {
		return nil, types.ErrInvalidAmount
	}
	addr, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}
	coins := sdk.NewCoins(sdk.NewCoin(types.Denom, math.NewInt(msg.AmountUnut)))
	if err := s.Keeper.bankKeeper.SendCoinsFromAccountToModule(ctx, addr, types.ModuleName, coins); err != nil {
		return nil, err
	}
	id := s.Keeper.GetNextLockID(ctx)
	lock := &types.TokenLock{
		Id:           id,
		Owner:        msg.Creator,
		AmountUnut:   msg.AmountUnut,
		DurationDays: msg.DurationDays,
		Multiplier:   multiplier,
		Weight:       msg.AmountUnut * multiplier,
		UnlockTime:   ctx.BlockTime().Unix() + msg.DurationDays*86400,
	}
	s.Keeper.SetLock(ctx, lock)
	s.Keeper.SetNextLockID(ctx, id+1)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"dao_lock_tokens",
		sdk.NewAttribute("owner", msg.Creator),
		sdk.NewAttribute("lock_id", math.NewIntFromUint64(id).String()),
		sdk.NewAttribute("amount_unut", int64ToString(msg.AmountUnut)),
		sdk.NewAttribute("weight", int64ToString(lock.Weight)),
	))
	return &types.MsgLockTokensResponse{LockId: id, Weight: lock.Weight}, nil
}

// UnlockTokens releases a lock after its unlock time. Early
// unlocks are rejected.
func (s msgServer) UnlockTokens(goCtx context.Context, msg *types.MsgUnlockTokens) (*types.MsgUnlockTokensResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	lock := s.Keeper.GetLock(ctx, msg.LockId)
	if lock == nil {
		return nil, types.ErrLockNotFound
	}
	if lock.Owner != msg.Creator {
		return nil, types.ErrNotLockOwner
	}
	if ctx.BlockTime().Unix() < lock.UnlockTime {
		return nil, types.ErrLockNotExpired
	}
	addr, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}
	coins := sdk.NewCoins(sdk.NewCoin(types.Denom, math.NewInt(lock.AmountUnut)))
	if err := s.Keeper.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, addr, coins); err != nil {
		return nil, err
	}
	s.Keeper.DeleteLock(ctx, msg.LockId)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"dao_unlock_tokens",
		sdk.NewAttribute("owner", msg.Creator),
		sdk.NewAttribute("lock_id", math.NewIntFromUint64(msg.LockId).String()),
		sdk.NewAttribute("amount_unut", int64ToString(lock.AmountUnut)),
	))
	return &types.MsgUnlockTokensResponse{}, nil
}

// SubmitProposal submits a text or param-change proposal. The
// voting period starts at the current height.
func (s msgServer) SubmitProposal(goCtx context.Context, msg *types.MsgSubmitProposal) (*types.MsgSubmitProposalResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if msg.Title == "" {
		return nil, types.ErrEmptyTitle
	}
	switch msg.Kind {
	case types.ProposalKindText:
	case types.ProposalKindParamChange:
		if msg.ParamKey != types.ParamMintPerFlop {
			return nil, types.ErrInvalidParam
		}
		v, err := strconv.ParseInt(msg.ParamValue, 10, 64)
		if err != nil || v <= 0 {
			return nil, types.ErrBadParamValue
		}
	default:
		return nil, types.ErrInvalidKind
	}
	_, _, votingPeriodBlocks := s.Keeper.GetParams(ctx)
	id := s.Keeper.GetNextProposalID(ctx)
	proposal := &types.Proposal{
		Id:           id,
		Proposer:     msg.Creator,
		Title:        msg.Title,
		Description:  msg.Description,
		Kind:         msg.Kind,
		ParamKey:     msg.ParamKey,
		ParamValue:   msg.ParamValue,
		Status:       types.ProposalStatusVoting,
		SubmitHeight: ctx.BlockHeight(),
		EndHeight:    ctx.BlockHeight() + votingPeriodBlocks,
	}
	s.Keeper.SetProposal(ctx, proposal)
	s.Keeper.SetNextProposalID(ctx, id+1)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"dao_submit_proposal",
		sdk.NewAttribute("proposal_id", math.NewIntFromUint64(id).String()),
		sdk.NewAttribute("proposer", msg.Creator),
		sdk.NewAttribute("kind", msg.Kind),
		sdk.NewAttribute("end_height", int64ToString(proposal.EndHeight)),
	))
	return &types.MsgSubmitProposalResponse{ProposalId: id, EndHeight: proposal.EndHeight}, nil
}

// Vote casts a vote weighted by the voter's locked tokens
// (snapshotted at vote time). One vote per voter per proposal; a
// voter with no locked tokens is rejected.
func (s msgServer) Vote(goCtx context.Context, msg *types.MsgVote) (*types.MsgVoteResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	switch msg.Choice {
	case types.VoteChoiceYes, types.VoteChoiceNo, types.VoteChoiceAbstain:
	default:
		return nil, types.ErrInvalidChoice
	}
	p := s.Keeper.GetProposal(ctx, msg.ProposalId)
	if p == nil {
		return nil, types.ErrProposalNotFound
	}
	if p.Status != types.ProposalStatusVoting || ctx.BlockHeight() > p.EndHeight {
		return nil, types.ErrProposalClosed
	}
	if s.Keeper.GetVote(ctx, msg.ProposalId, msg.Creator) != nil {
		return nil, types.ErrAlreadyVoted
	}
	weight := s.Keeper.GetVotingWeight(ctx, msg.Creator)
	if weight <= 0 {
		return nil, types.ErrNoVotingWeight
	}
	s.Keeper.SetVote(ctx, &types.Vote{
		ProposalId: msg.ProposalId,
		Voter:      msg.Creator,
		Choice:     msg.Choice,
		Weight:     weight,
	})
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"dao_vote",
		sdk.NewAttribute("proposal_id", math.NewIntFromUint64(msg.ProposalId).String()),
		sdk.NewAttribute("voter", msg.Creator),
		sdk.NewAttribute("choice", msg.Choice),
		sdk.NewAttribute("weight", int64ToString(weight)),
	))
	return &types.MsgVoteResponse{Weight: weight}, nil
}
