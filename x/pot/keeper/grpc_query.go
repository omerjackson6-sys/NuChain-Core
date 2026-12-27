package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/nuchain/nuchain/x/pot/types"
)

// queryServer is the Proof of Thought query server.
type queryServer struct {
	Keeper
	types.UnimplementedQueryServer
}

// NewQueryServer returns a pot query server.
func NewQueryServer(k Keeper) types.QueryServer {
	return &queryServer{Keeper: k}
}

var _ types.QueryServer = queryServer{}

// Task returns one task by id.
func (s queryServer) Task(goCtx context.Context, req *types.QueryTaskRequest) (*types.QueryTaskResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	task := s.Keeper.GetTask(ctx, req.TaskId)
	if task == nil {
		return nil, types.ErrUnknownTask
	}
	return &types.QueryTaskResponse{Task: task}, nil
}

// Tasks returns every task.
func (s queryServer) Tasks(goCtx context.Context, _ *types.QueryTasksRequest) (*types.QueryTasksResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryTasksResponse{Tasks: s.Keeper.GetAllTasks(ctx)}, nil
}

// Receipt returns one accepted receipt by thinker + nonce.
func (s queryServer) Receipt(goCtx context.Context, req *types.QueryReceiptRequest) (*types.QueryReceiptResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	r := s.Keeper.GetReceipt(ctx, req.Thinker, req.Nonce)
	if r == nil {
		return nil, types.ErrReplay
	}
	return &types.QueryReceiptResponse{Receipt: r}, nil
}

// Thinker returns a registered thinker's state.
func (s queryServer) Thinker(goCtx context.Context, req *types.QueryThinkerRequest) (*types.QueryThinkerResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	th := s.Keeper.GetThinker(ctx, req.Address)
	if th == nil {
		return nil, types.ErrUnknownThinker
	}
	return &types.QueryThinkerResponse{Thinker: th}, nil
}

// Stats returns chain-wide Proof of Thought state.
func (s queryServer) Stats(goCtx context.Context, _ *types.QueryStatsRequest) (*types.QueryStatsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	totalMinted := s.Keeper.GetTotalMinted(ctx)
	_, capNu, _, _ := s.Keeper.GetParams(ctx)
	return &types.QueryStatsResponse{Stats: &types.Stats{
		TotalMintedNu:  totalMinted / types.UnuPerNu,
		TotalMintedUnu: totalMinted,
		ReceiptsCount:  s.Keeper.GetReceiptCount(ctx),
		TasksCount:     int64(len(s.Keeper.GetAllTasks(ctx))),
		CapNu:          capNu,
	}}, nil
}
