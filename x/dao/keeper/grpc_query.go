package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/nuchain/nuchain/x/dao/types"
)

// queryServer is the DAO query server.
type queryServer struct {
	Keeper
	types.UnimplementedQueryServer
}

// NewQueryServer returns a dao query server.
func NewQueryServer(k Keeper) types.QueryServer {
	return &queryServer{Keeper: k}
}

var _ types.QueryServer = queryServer{}

// Lock returns one token lock by id.
func (s queryServer) Lock(goCtx context.Context, req *types.QueryLockRequest) (*types.QueryLockResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	lock := s.Keeper.GetLock(ctx, req.LockId)
	if lock == nil {
		return nil, types.ErrLockNotFound
	}
	return &types.QueryLockResponse{Lock: lock}, nil
}

// Locks returns every lock owned by an address.
func (s queryServer) Locks(goCtx context.Context, req *types.QueryLocksRequest) (*types.QueryLocksResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryLocksResponse{Locks: s.Keeper.GetLocksByOwner(ctx, req.Owner)}, nil
}

// Proposal returns one proposal by id.
func (s queryServer) Proposal(goCtx context.Context, req *types.QueryProposalRequest) (*types.QueryProposalResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	p := s.Keeper.GetProposal(ctx, req.ProposalId)
	if p == nil {
		return nil, types.ErrProposalNotFound
	}
	return &types.QueryProposalResponse{Proposal: p}, nil
}

// Proposals returns every proposal.
func (s queryServer) Proposals(goCtx context.Context, _ *types.QueryProposalsRequest) (*types.QueryProposalsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryProposalsResponse{Proposals: s.Keeper.GetAllProposals(ctx)}, nil
}

// Vote returns one voter's vote on a proposal.
func (s queryServer) Vote(goCtx context.Context, req *types.QueryVoteRequest) (*types.QueryVoteResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	v := s.Keeper.GetVote(ctx, req.ProposalId, req.Voter)
	if v == nil {
		return nil, types.ErrProposalNotFound
	}
	return &types.QueryVoteResponse{Vote: v}, nil
}

// Params returns the DAO module parameters.
func (s queryServer) Params(goCtx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	mintPerFlop, feeSharePct, votingPeriodBlocks := s.Keeper.GetParams(ctx)
	return &types.QueryParamsResponse{Params: &types.DaoParams{
		MintPerFlop:        mintPerFlop,
		FeeSharePct:        feeSharePct,
		VotingPeriodBlocks: votingPeriodBlocks,
	}}, nil
}

// Stats returns chain-wide DAO state.
func (s queryServer) Stats(goCtx context.Context, _ *types.QueryStatsRequest) (*types.QueryStatsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryStatsResponse{Stats: &types.DaoStats{
		TotalMintedUnut:          s.Keeper.GetTotalMinted(ctx),
		ProposalsCount:           int64(len(s.Keeper.GetAllProposals(ctx))),
		TreasuryUnut:             s.Keeper.TreasuryBalance(ctx),
		FeeShareDistributedUnu:   s.Keeper.GetFeeShareDistributed(ctx),
	}}, nil
}

// Treasury returns the DAO treasury balance, in unut.
func (s queryServer) Treasury(goCtx context.Context, _ *types.QueryTreasuryRequest) (*types.QueryTreasuryResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryTreasuryResponse{TreasuryUnut: s.Keeper.TreasuryBalance(ctx)}, nil
}
