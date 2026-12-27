package types

import (
	"fmt"

	"github.com/nuchain/nuchain/x/pot/core"
)

// DefaultGenesis returns the default pot genesis state: the five
// demo tasks, the tokenomics params, zero minted.
func DefaultGenesis() *GenesisState {
	tasks := core.MakeTasks()
	gs := &GenesisState{
		RewardNu:       StartRewardNu,
		CapNu:          MaxSupplyNu,
		SlashUnu:       SlashUnu,
		MinStakeUnu:    MinStakeUnu,
		TotalMintedUnu: 0,
		ReceiptsCount:  0,
	}
	for _, id := range []string{"task-1", "task-2", "task-3", "task-4", "task-5"} {
		t := tasks[id]
		gs.Tasks = append(gs.Tasks, &ThoughtTask{
			TaskId:  t.TaskID,
			ModelId: t.ModelID,
			Inputs:  t.Inputs,
			Payer:   t.Payer,
			Reward:  t.Reward,
		})
	}
	return gs
}

// ValidateGenesis validates the pot genesis state.
func ValidateGenesis(gs *GenesisState) error {
	if gs.RewardNu < 1 || gs.RewardNu > StartRewardNu {
		return fmt.Errorf("reward_nu must be between 1 and %d", StartRewardNu)
	}
	if gs.CapNu != MaxSupplyNu {
		return fmt.Errorf("cap_nu must be %d", MaxSupplyNu)
	}
	if gs.SlashUnu < 0 || gs.MinStakeUnu < 0 {
		return fmt.Errorf("slash_unu and min_stake_unu must be non-negative")
	}
	seen := map[string]bool{}
	for _, t := range gs.Tasks {
		if t.TaskId == "" {
			return fmt.Errorf("task with empty task_id")
		}
		if seen[t.TaskId] {
			return fmt.Errorf("duplicate task %q", t.TaskId)
		}
		seen[t.TaskId] = true
		if t.Payer == "" {
			return fmt.Errorf("task %q has no payer", t.TaskId)
		}
		if err := core.ValidateTaskInputs(t.ModelId, t.Inputs); err != nil {
			return fmt.Errorf("task %q: %w", t.TaskId, err)
		}
		if t.Reward < 1 || t.Reward > StartRewardNu {
			return fmt.Errorf("task %q reward must be between 1 and %d", t.TaskId, StartRewardNu)
		}
	}
	return nil
}
