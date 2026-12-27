package types

import (
	"fmt"
	"strconv"
)

// DefaultGenesis returns the default dao genesis state: the dev
// default params, the one small public treasury allocation, empty
// locks/proposals, zero minted.
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params: &DaoParams{
			MintPerFlop:        DefaultMintPerFlop,
			FeeSharePct:        DefaultFeeSharePct,
			VotingPeriodBlocks: DefaultVotingPeriodBlocks,
		},
		TreasuryAllocationUnut: DefaultTreasuryAllocationUnut,
		Locks:                  []*TokenLock{},
		Proposals:              []*Proposal{},
		Votes:                  []*Vote{},
		TotalMintedUnut:        0,
		NextProposalId:         1,
		NextLockId:             1,
	}
}

// ValidateGenesis validates the dao genesis state.
func ValidateGenesis(gs *GenesisState) error {
	if gs.Params == nil {
		return fmt.Errorf("dao params must not be nil")
	}
	if gs.Params.MintPerFlop <= 0 {
		return fmt.Errorf("mint_per_flop must be positive")
	}
	if gs.Params.FeeSharePct < 0 || gs.Params.FeeSharePct > 100 {
		return fmt.Errorf("fee_share_pct must be between 0 and 100")
	}
	if gs.Params.VotingPeriodBlocks <= 0 {
		return fmt.Errorf("voting_period_blocks must be positive")
	}
	if gs.TreasuryAllocationUnut < 0 {
		return fmt.Errorf("treasury_allocation_unut must be non-negative")
	}
	seenLocks := map[uint64]bool{}
	for _, l := range gs.Locks {
		if seenLocks[l.Id] {
			return fmt.Errorf("duplicate lock id %d", l.Id)
		}
		seenLocks[l.Id] = true
		if _, ok := LockMultipliers[l.DurationDays]; !ok {
			return fmt.Errorf("lock %d has invalid duration_days %d", l.Id, l.DurationDays)
		}
		if l.Weight != l.AmountUnut*l.Multiplier {
			return fmt.Errorf("lock %d weight does not equal amount * multiplier", l.Id)
		}
	}
	seenProposals := map[uint64]bool{}
	for _, p := range gs.Proposals {
		if seenProposals[p.Id] {
			return fmt.Errorf("duplicate proposal id %d", p.Id)
		}
		seenProposals[p.Id] = true
		if p.Kind == ProposalKindParamChange {
			if p.ParamKey != ParamMintPerFlop {
				return fmt.Errorf("proposal %d has invalid param_key %q", p.Id, p.ParamKey)
			}
			if _, err := strconv.ParseInt(p.ParamValue, 10, 64); err != nil {
				return fmt.Errorf("proposal %d has non-integer param_value", p.Id)
			}
		}
	}
	return nil
}
