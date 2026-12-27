package keeper

import (
	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/nuchain/nuchain/x/dao/types"
)

// InitGenesis seeds the module from genesis state: the params, the
// one-time treasury allocation (minted to the dao module account),
// and any exported locks, proposals, votes and counters. On the
// live dev chain InitGenesis never runs (the module was added
// later); EnsureInitialized does the equivalent lazily at the first
// block after the upgrade.
func (k Keeper) InitGenesis(ctx sdk.Context, gs *types.GenesisState) {
	if gs.Params != nil {
		k.SetParams(ctx, gs.Params.MintPerFlop, gs.Params.FeeSharePct, gs.Params.VotingPeriodBlocks)
	}
	if gs.TreasuryAllocationUnut > 0 {
		coins := sdk.NewCoins(sdk.NewCoin(types.Denom, math.NewInt(gs.TreasuryAllocationUnut)))
		if err := k.bankKeeper.MintCoins(ctx, types.ModuleName, coins); err != nil {
			panic(err)
		}
	}
	for _, l := range gs.Locks {
		lock := l
		k.SetLock(ctx, lock)
	}
	for _, p := range gs.Proposals {
		proposal := p
		k.SetProposal(ctx, proposal)
	}
	for _, v := range gs.Votes {
		vote := v
		k.SetVote(ctx, vote)
	}
	k.SetTotalMinted(ctx, gs.TotalMintedUnut)
	if gs.NextProposalId > 0 {
		k.SetNextProposalID(ctx, gs.NextProposalId)
	}
	if gs.NextLockId > 0 {
		k.SetNextLockID(ctx, gs.NextLockId)
	}
	k.SetInitialized(ctx)
}

// ExportGenesis returns the current module state.
func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	mintPerFlop, feeSharePct, votingPeriodBlocks := k.GetParams(ctx)
	return &types.GenesisState{
		Params: &types.DaoParams{
			MintPerFlop:        mintPerFlop,
			FeeSharePct:        feeSharePct,
			VotingPeriodBlocks: votingPeriodBlocks,
		},
		// The treasury allocation is one-time and travels with the
		// bank genesis (the dao module account balance); export
		// reports 0 here so a re-import does not mint it twice.
		TreasuryAllocationUnut: 0,
		Locks:                  k.GetAllLocks(ctx),
		Proposals:              k.GetAllProposals(ctx),
		Votes:                  k.GetAllVotes(ctx),
		TotalMintedUnut:        k.GetTotalMinted(ctx),
		NextProposalId:         k.GetNextProposalID(ctx),
		NextLockId:             k.GetNextLockID(ctx),
	}
}
