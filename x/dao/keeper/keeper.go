package keeper

import (
	"encoding/binary"
	"strconv"

	corestore "cosmossdk.io/core/store"
	storetypes "cosmossdk.io/store/types"
	"cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	pottypes "github.com/nuchain/nuchain/x/pot/types"
	"github.com/nuchain/nuchain/x/dao/types"
)

// Keeper is the DAO keeper. It holds the Nu token parameters, the
// token locks (governance weight), proposals and votes, and the
// treasury. New Nu tokens enter circulation only two ways: the
// one-time genesis allocation to the treasury, and the work mint
// (MintForWork, called by the pot module after a receipt verifies).
// There is no discretionary mint message.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeService corestore.KVStoreService
	bankKeeper   types.BankKeeper
	potKeeper    types.PotKeeper // set after construction (see SetPotKeeper)
}

// NewKeeper creates a dao keeper. potKeeper may be nil at
// construction (the pot keeper is built after the dao keeper in
// app.go, because pot needs the dao keeper for the work mint);
// call SetPotKeeper before the chain starts.
func NewKeeper(cdc codec.BinaryCodec, storeService corestore.KVStoreService, bankKeeper types.BankKeeper, potKeeper types.PotKeeper) Keeper {
	return Keeper{cdc: cdc, storeService: storeService, bankKeeper: bankKeeper, potKeeper: potKeeper}
}

// SetPotKeeper wires the pot keeper in after construction (needed
// for the fee share: the share goes to staked thinkers).
func (k *Keeper) SetPotKeeper(pk types.PotKeeper) {
	k.potKeeper = pk
}

// store returns the module's KV store for the context.
func (k Keeper) store(ctx sdk.Context) corestore.KVStore {
	return k.storeService.OpenKVStore(ctx)
}

// ---------------------------------------------------------------- params

// SetParams stores the module params.
func (k Keeper) SetParams(ctx sdk.Context, mintPerFlop, feeSharePct, votingPeriodBlocks int64) {
	bz := make([]byte, 24)
	binary.BigEndian.PutUint64(bz[0:8], uint64(mintPerFlop))
	binary.BigEndian.PutUint64(bz[8:16], uint64(feeSharePct))
	binary.BigEndian.PutUint64(bz[16:24], uint64(votingPeriodBlocks))
	if err := k.store(ctx).Set(types.ParamsKey, bz); err != nil {
		panic(err)
	}
}

// GetParams returns the module params (dev defaults if unset).
func (k Keeper) GetParams(ctx sdk.Context) (mintPerFlop, feeSharePct, votingPeriodBlocks int64) {
	bz, err := k.store(ctx).Get(types.ParamsKey)
	if err != nil || bz == nil {
		return types.DefaultMintPerFlop, types.DefaultFeeSharePct, types.DefaultVotingPeriodBlocks
	}
	return int64(binary.BigEndian.Uint64(bz[0:8])), int64(binary.BigEndian.Uint64(bz[8:16])),
		int64(binary.BigEndian.Uint64(bz[16:24]))
}

// SetMintPerFlop updates only the mint rate (used when a
// param-change proposal passes).
func (k Keeper) SetMintPerFlop(ctx sdk.Context, mintPerFlop int64) {
	_, feeSharePct, votingPeriodBlocks := k.GetParams(ctx)
	k.SetParams(ctx, mintPerFlop, feeSharePct, votingPeriodBlocks)
}

// ---------------------------------------------------------------- init

// IsInitialized reports whether the module has been initialized
// (genesis on a fresh chain, lazy init on the live dev chain).
func (k Keeper) IsInitialized(ctx sdk.Context) bool {
	bz, err := k.store(ctx).Get(types.InitializedKey)
	return err == nil && len(bz) == 1 && bz[0] == 1
}

// SetInitialized marks the module initialized.
func (k Keeper) SetInitialized(ctx sdk.Context) {
	if err := k.store(ctx).Set(types.InitializedKey, []byte{1}); err != nil {
		panic(err)
	}
}

// EnsureInitialized is the lazy init for the live chain: the dao
// store did not exist at genesis (the module was added later), so
// the first block after the upgrade seeds the dev-default params
// and mints the one-time treasury allocation. On a fresh chain
// InitGenesis does this instead; EnsureInitialized is a no-op
// there because the flag is already set.
func (k Keeper) EnsureInitialized(ctx sdk.Context) {
	if k.IsInitialized(ctx) {
		return
	}
	k.SetParams(ctx, types.DefaultMintPerFlop, types.DefaultFeeSharePct, types.DefaultVotingPeriodBlocks)
	alloc := int64(types.DefaultTreasuryAllocationUnut)
	if alloc > 0 {
		coins := sdk.NewCoins(sdk.NewCoin(types.Denom, math.NewInt(alloc)))
		if err := k.bankKeeper.MintCoins(ctx, types.ModuleName, coins); err != nil {
			panic(err)
		}
	}
	k.SetInitialized(ctx)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"dao_initialized",
		sdk.NewAttribute("treasury_allocation_unut", math.NewInt(alloc).String()),
	))
}

// ---------------------------------------------------------------- counters

func (k Keeper) getUint64(ctx sdk.Context, key []byte) int64 {
	bz, err := k.store(ctx).Get(key)
	if err != nil || bz == nil {
		return 0
	}
	return int64(binary.BigEndian.Uint64(bz))
}

func (k Keeper) setUint64(ctx sdk.Context, key []byte, v int64) {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, uint64(v))
	if err := k.store(ctx).Set(key, bz); err != nil {
		panic(err)
	}
}

// GetTotalMinted returns the total Nu tokens minted by work, in unut.
func (k Keeper) GetTotalMinted(ctx sdk.Context) int64 {
	return k.getUint64(ctx, types.TotalMintedKey)
}

// SetTotalMinted stores the total minted, in unut.
func (k Keeper) SetTotalMinted(ctx sdk.Context, v int64) {
	k.setUint64(ctx, types.TotalMintedKey, v)
}

// GetFeeShareDistributed returns the total tx fees (unu) sent to
// thinkers so far.
func (k Keeper) GetFeeShareDistributed(ctx sdk.Context) int64 {
	return k.getUint64(ctx, types.FeeShareDistributedKey)
}

// SetFeeShareDistributed stores the fee-share total.
func (k Keeper) SetFeeShareDistributed(ctx sdk.Context, v int64) {
	k.setUint64(ctx, types.FeeShareDistributedKey, v)
}

// GetNextProposalID returns the next proposal id (1-based).
func (k Keeper) GetNextProposalID(ctx sdk.Context) uint64 {
	v := k.getUint64(ctx, types.NextProposalIDKey)
	if v == 0 {
		return 1
	}
	return uint64(v)
}

// SetNextProposalID stores the next proposal id.
func (k Keeper) SetNextProposalID(ctx sdk.Context, id uint64) {
	k.setUint64(ctx, types.NextProposalIDKey, int64(id))
}

// GetNextLockID returns the next lock id (1-based).
func (k Keeper) GetNextLockID(ctx sdk.Context) uint64 {
	v := k.getUint64(ctx, types.NextLockIDKey)
	if v == 0 {
		return 1
	}
	return uint64(v)
}

// SetNextLockID stores the next lock id.
func (k Keeper) SetNextLockID(ctx sdk.Context, id uint64) {
	k.setUint64(ctx, types.NextLockIDKey, int64(id))
}

// ---------------------------------------------------------------- treasury + work mint

// TreasuryBalance returns the DAO treasury balance, in unut: the
// dao module account's unut balance MINUS the tokens currently
// locked for governance (locks are also held by the module account,
// so a raw balance would overstate the treasury by the locked
// amount).
func (k Keeper) TreasuryBalance(ctx sdk.Context) int64 {
	balance := k.bankKeeper.GetBalance(ctx, types.ModuleAddress(), types.Denom).Amount.Int64()
	locked := int64(0)
	for _, l := range k.GetAllLocks(ctx) {
		locked += l.AmountUnut
	}
	treasury := balance - locked
	if treasury < 0 {
		return 0
	}
	return treasury
}

// MintForWork mints Nu tokens to a thinker for verified work:
// mint = mint_per_flop x FLOPs, paid in unut. This is the ONLY
// ongoing mint path (plus the one-time treasury allocation). It is
// called by the pot module after a receipt verifies — never by a
// user message, so no one can mint at will.
func (k Keeper) MintForWork(ctx sdk.Context, thinker string, flops int64) error {
	mintPerFlop, _, _ := k.GetParams(ctx)
	amount := flops * mintPerFlop
	if amount <= 0 {
		return nil
	}
	addr, err := sdk.AccAddressFromBech32(thinker)
	if err != nil {
		return err
	}
	coins := sdk.NewCoins(sdk.NewCoin(types.Denom, math.NewInt(amount)))
	if err := k.bankKeeper.MintCoins(ctx, types.ModuleName, coins); err != nil {
		return err
	}
	if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, addr, coins); err != nil {
		return err
	}
	k.SetTotalMinted(ctx, k.GetTotalMinted(ctx)+amount)
	return nil
}

// ---------------------------------------------------------------- locks

func lockKey(id uint64) []byte {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, id)
	return append(types.LockKeyPrefix, bz...)
}

// SetLock stores a token lock.
func (k Keeper) SetLock(ctx sdk.Context, l *types.TokenLock) {
	bz, err := k.cdc.Marshal(l)
	if err != nil {
		panic(err)
	}
	if err := k.store(ctx).Set(lockKey(l.Id), bz); err != nil {
		panic(err)
	}
}

// GetLock returns a lock by id, or nil.
func (k Keeper) GetLock(ctx sdk.Context, id uint64) *types.TokenLock {
	bz, err := k.store(ctx).Get(lockKey(id))
	if err != nil || bz == nil {
		return nil
	}
	var l types.TokenLock
	if err := k.cdc.Unmarshal(bz, &l); err != nil {
		panic(err)
	}
	return &l
}

// DeleteLock removes a lock.
func (k Keeper) DeleteLock(ctx sdk.Context, id uint64) {
	if err := k.store(ctx).Delete(lockKey(id)); err != nil {
		panic(err)
	}
}

// GetAllLocks returns every lock, ordered by id.
func (k Keeper) GetAllLocks(ctx sdk.Context) []*types.TokenLock {
	store := k.store(ctx)
	it, err := store.Iterator(types.LockKeyPrefix, storetypes.PrefixEndBytes(types.LockKeyPrefix))
	if err != nil {
		panic(err)
	}
	defer it.Close()
	var locks []*types.TokenLock
	for ; it.Valid(); it.Next() {
		var l types.TokenLock
		if err := k.cdc.Unmarshal(it.Value(), &l); err != nil {
			panic(err)
		}
		locks = append(locks, &l)
	}
	return locks
}

// GetLocksByOwner returns every lock owned by an address.
func (k Keeper) GetLocksByOwner(ctx sdk.Context, owner string) []*types.TokenLock {
	var out []*types.TokenLock
	for _, l := range k.GetAllLocks(ctx) {
		if l.Owner == owner {
			out = append(out, l)
		}
	}
	return out
}

// GetVotingWeight returns an address's voting weight: the sum of
// its locked-token weights. Raw holdings do not govern.
func (k Keeper) GetVotingWeight(ctx sdk.Context, owner string) int64 {
	var weight int64
	for _, l := range k.GetLocksByOwner(ctx, owner) {
		weight += l.Weight
	}
	return weight
}

// ---------------------------------------------------------------- proposals

func proposalKey(id uint64) []byte {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, id)
	return append(types.ProposalKeyPrefix, bz...)
}

// SetProposal stores a proposal.
func (k Keeper) SetProposal(ctx sdk.Context, p *types.Proposal) {
	bz, err := k.cdc.Marshal(p)
	if err != nil {
		panic(err)
	}
	if err := k.store(ctx).Set(proposalKey(p.Id), bz); err != nil {
		panic(err)
	}
}

// GetProposal returns a proposal by id, or nil.
func (k Keeper) GetProposal(ctx sdk.Context, id uint64) *types.Proposal {
	bz, err := k.store(ctx).Get(proposalKey(id))
	if err != nil || bz == nil {
		return nil
	}
	var p types.Proposal
	if err := k.cdc.Unmarshal(bz, &p); err != nil {
		panic(err)
	}
	return &p
}

// GetAllProposals returns every proposal, ordered by id.
func (k Keeper) GetAllProposals(ctx sdk.Context) []*types.Proposal {
	store := k.store(ctx)
	it, err := store.Iterator(types.ProposalKeyPrefix, storetypes.PrefixEndBytes(types.ProposalKeyPrefix))
	if err != nil {
		panic(err)
	}
	defer it.Close()
	var proposals []*types.Proposal
	for ; it.Valid(); it.Next() {
		var p types.Proposal
		if err := k.cdc.Unmarshal(it.Value(), &p); err != nil {
			panic(err)
		}
		proposals = append(proposals, &p)
	}
	return proposals
}

// ---------------------------------------------------------------- votes

func voteKey(proposalID uint64, voter string) []byte {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, proposalID)
	return append(append(types.VoteKeyPrefix, bz...), []byte(voter)...)
}

func votePrefix(proposalID uint64) []byte {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, proposalID)
	return append(types.VoteKeyPrefix, bz...)
}

// SetVote stores a vote.
func (k Keeper) SetVote(ctx sdk.Context, v *types.Vote) {
	bz, err := k.cdc.Marshal(v)
	if err != nil {
		panic(err)
	}
	if err := k.store(ctx).Set(voteKey(v.ProposalId, v.Voter), bz); err != nil {
		panic(err)
	}
}

// GetVote returns a voter's vote on a proposal, or nil.
func (k Keeper) GetVote(ctx sdk.Context, proposalID uint64, voter string) *types.Vote {
	bz, err := k.store(ctx).Get(voteKey(proposalID, voter))
	if err != nil || bz == nil {
		return nil
	}
	var v types.Vote
	if err := k.cdc.Unmarshal(bz, &v); err != nil {
		panic(err)
	}
	return &v
}

// GetVotesByProposal returns every vote on a proposal.
func (k Keeper) GetVotesByProposal(ctx sdk.Context, proposalID uint64) []*types.Vote {
	prefix := votePrefix(proposalID)
	store := k.store(ctx)
	it, err := store.Iterator(prefix, storetypes.PrefixEndBytes(prefix))
	if err != nil {
		panic(err)
	}
	defer it.Close()
	var votes []*types.Vote
	for ; it.Valid(); it.Next() {
		var v types.Vote
		if err := k.cdc.Unmarshal(it.Value(), &v); err != nil {
			panic(err)
		}
		votes = append(votes, &v)
	}
	return votes
}

// GetAllVotes returns every vote (for export).
func (k Keeper) GetAllVotes(ctx sdk.Context) []*types.Vote {
	store := k.store(ctx)
	it, err := store.Iterator(types.VoteKeyPrefix, storetypes.PrefixEndBytes(types.VoteKeyPrefix))
	if err != nil {
		panic(err)
	}
	defer it.Close()
	var votes []*types.Vote
	for ; it.Valid(); it.Next() {
		var v types.Vote
		if err := k.cdc.Unmarshal(it.Value(), &v); err != nil {
			panic(err)
		}
		votes = append(votes, &v)
	}
	return votes
}

// ---------------------------------------------------------------- tally + fee share (EndBlocker)

// TallyProposals closes every proposal whose voting period has
// ended: yes weight > no weight passes (no quorum in this dev
// milestone). A passed param-change proposal applies its new
// parameter immediately.
func (k Keeper) TallyProposals(ctx sdk.Context) {
	for _, p := range k.GetAllProposals(ctx) {
		if p.Status != types.ProposalStatusVoting {
			continue
		}
		if ctx.BlockHeight() < p.EndHeight {
			continue
		}
		var yes, no, abstain int64
		for _, v := range k.GetVotesByProposal(ctx, p.Id) {
			switch v.Choice {
			case types.VoteChoiceYes:
				yes += v.Weight
			case types.VoteChoiceNo:
				no += v.Weight
			case types.VoteChoiceAbstain:
				abstain += v.Weight
			}
		}
		p.YesWeight, p.NoWeight, p.AbstainWeight = yes, no, abstain
		if yes > no {
			p.Status = types.ProposalStatusPassed
			if p.Kind == types.ProposalKindParamChange && p.ParamKey == types.ParamMintPerFlop {
				if v, err := parsePositiveInt(p.ParamValue); err == nil {
					k.SetMintPerFlop(ctx, v)
				}
			}
		} else {
			p.Status = types.ProposalStatusRejected
		}
		k.SetProposal(ctx, p)
		ctx.EventManager().EmitEvent(sdk.NewEvent(
			"dao_proposal_tallied",
			sdk.NewAttribute("proposal_id", uint64ToString(p.Id)),
			sdk.NewAttribute("status", p.Status),
			sdk.NewAttribute("yes_weight", int64ToString(yes)),
			sdk.NewAttribute("no_weight", int64ToString(no)),
			sdk.NewAttribute("abstain_weight", int64ToString(abstain)),
		))
	}
}

// DistributeFeeShare routes a share of the tx fees collected in
// this block (unu, sitting in the fee collector) to staked
// thinkers, pro-rata by stake (TOKENOMICS.md hardening rule 4).
// The remainder of the fees stays in the fee collector for the
// validators (distribution module, next block). If there are no
// staked thinkers, nothing moves.
func (k Keeper) DistributeFeeShare(ctx sdk.Context) {
	if k.potKeeper == nil {
		return
	}
	_, feeSharePct, _ := k.GetParams(ctx)
	if feeSharePct <= 0 {
		return
	}
	feeCollectorAddr := authtypes.NewModuleAddress(authtypes.FeeCollectorName)
	bal := k.bankKeeper.GetBalance(ctx, feeCollectorAddr, pottypes.Denom)
	if bal.Amount.IsZero() {
		return
	}
	share := bal.Amount.MulRaw(feeSharePct).QuoRaw(100)
	if share.IsZero() {
		return
	}
	thinkers := k.potKeeper.GetAllThinkers(ctx)
	var totalStake int64
	for _, th := range thinkers {
		if th.Stake > 0 {
			totalStake += th.Stake
		}
	}
	if totalStake <= 0 {
		return
	}
	coins := sdk.NewCoins(sdk.NewCoin(pottypes.Denom, share))
	if err := k.bankKeeper.SendCoinsFromModuleToModule(ctx, authtypes.FeeCollectorName, types.ModuleName, coins); err != nil {
		return
	}
	var distributed int64
	for _, th := range thinkers {
		if th.Stake <= 0 {
			continue
		}
		amt := share.MulRaw(th.Stake).QuoRaw(totalStake)
		if amt.IsZero() {
			continue
		}
		addr, err := sdk.AccAddressFromBech32(th.Address)
		if err != nil {
			continue
		}
		if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, addr, sdk.NewCoins(sdk.NewCoin(pottypes.Denom, amt))); err != nil {
			continue
		}
		distributed += amt.Int64()
	}
	if distributed > 0 {
		k.SetFeeShareDistributed(ctx, k.GetFeeShareDistributed(ctx)+distributed)
		ctx.EventManager().EmitEvent(sdk.NewEvent(
			"dao_fee_share",
			sdk.NewAttribute("distributed_unu", int64ToString(distributed)),
		))
	}
}

// ---------------------------------------------------------------- blockers

// BeginBlocker runs the lazy init (first block after the upgrade).
func (k Keeper) BeginBlocker(ctx sdk.Context) {
	k.EnsureInitialized(ctx)
}

// EndBlocker tallies finished proposals and distributes the fee
// share to thinkers.
func (k Keeper) EndBlocker(ctx sdk.Context) {
	k.TallyProposals(ctx)
	k.DistributeFeeShare(ctx)
}

func int64ToString(v int64) string {
	return math.NewInt(v).String()
}

func uint64ToString(v uint64) string {
	return math.NewIntFromUint64(v).String()
}

func parsePositiveInt(s string) (int64, error) {
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil || v <= 0 {
		return 0, err
	}
	return v, nil
}
