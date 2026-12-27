package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/nuchain/nuchain/x/pot/core"
	"github.com/nuchain/nuchain/x/pot/types"
)

// InitGenesis seeds the module from genesis state: the five demo
// tasks, the params, and (on export) the minted counters.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) {
	k.SetParams(ctx, gs.RewardNu, gs.CapNu, gs.SlashUnu, gs.MinStakeUnu)
	for _, task := range gs.Tasks {
		t := task
		k.SetTask(ctx, t)
	}
	k.SetTotalMinted(ctx, gs.TotalMintedUnu)
	k.SetReceiptCount(ctx, gs.ReceiptsCount)
}

// ExportGenesis returns the current module state.
func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	rewardNu, capNu, slashUnu, minStakeUnu := k.GetParams(ctx)
	return &types.GenesisState{
		Tasks:          k.GetAllTasks(ctx),
		RewardNu:       rewardNu,
		CapNu:          capNu,
		SlashUnu:       slashUnu,
		MinStakeUnu:    minStakeUnu,
		TotalMintedUnu: k.GetTotalMinted(ctx),
		ReceiptsCount:  k.GetReceiptCount(ctx),
	}
}

// DefaultGenesisTasks returns the five demo tasks, identical to the
// Python and Go demos.
func DefaultGenesisTasks() []*types.ThoughtTask {
	tasks := core.MakeTasks()
	out := make([]*types.ThoughtTask, 0, len(tasks))
	for _, id := range []string{"task-1", "task-2", "task-3", "task-4", "task-5"} {
		t := tasks[id]
		out = append(out, &types.ThoughtTask{
			TaskId:  t.TaskID,
			ModelId: t.ModelID,
			Inputs:  t.Inputs,
			Payer:   t.Payer,
			Reward:  t.Reward,
		})
	}
	return out
}
