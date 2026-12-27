package keeper

import (
	"encoding/binary"
	"fmt"

	corestore "cosmossdk.io/core/store"
	storetypes "cosmossdk.io/store/types"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/nuchain/nuchain/x/pot/core"
	"github.com/nuchain/nuchain/x/pot/types"
)

// Keeper is the Proof of Thought keeper. It holds the task
// registry, registered thinkers (stakes + public keys), accepted
// receipts (the replay set), and the total minted. Rewards are paid
// by minting $NU through the bank keeper into the pot module
// account and then to the thinker. The dao keeper is called after
// a receipt verifies to mint the thinker's Nu token reward.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeService corestore.KVStoreService
	bankKeeper   types.BankKeeper
	daoKeeper    types.DaoKeeper
}

// NewKeeper creates a pot keeper. daoKeeper may be nil (the dao
// module did not exist when the chain started); the work mint is
// skipped while it is nil.
func NewKeeper(cdc codec.BinaryCodec, storeService corestore.KVStoreService, bankKeeper types.BankKeeper, daoKeeper types.DaoKeeper) Keeper {
	return Keeper{cdc: cdc, storeService: storeService, bankKeeper: bankKeeper, daoKeeper: daoKeeper}
}

// store returns the module's KV store for the context.
func (k Keeper) store(ctx sdk.Context) corestore.KVStore {
	return k.storeService.OpenKVStore(ctx)
}

// ---------------------------------------------------------------- params

// ParamsKey is the store key for the module params (one item).
var ParamsKey = []byte{0x00}

// SetParams stores the module params.
func (k Keeper) SetParams(ctx sdk.Context, rewardNu, capNu, slashUnu, minStakeUnu int64) {
	bz := make([]byte, 32)
	binary.BigEndian.PutUint64(bz[0:8], uint64(rewardNu))
	binary.BigEndian.PutUint64(bz[8:16], uint64(capNu))
	binary.BigEndian.PutUint64(bz[16:24], uint64(slashUnu))
	binary.BigEndian.PutUint64(bz[24:32], uint64(minStakeUnu))
	if err := k.store(ctx).Set(ParamsKey, bz); err != nil {
		panic(err)
	}
}

// GetParams returns the module params (defaults if unset).
func (k Keeper) GetParams(ctx sdk.Context) (rewardNu, capNu, slashUnu, minStakeUnu int64) {
	bz, err := k.store(ctx).Get(ParamsKey)
	if err != nil || bz == nil {
		return types.StartRewardNu, types.MaxSupplyNu, types.SlashUnu, types.MinStakeUnu
	}
	return int64(binary.BigEndian.Uint64(bz[0:8])), int64(binary.BigEndian.Uint64(bz[8:16])),
		int64(binary.BigEndian.Uint64(bz[16:24])), int64(binary.BigEndian.Uint64(bz[24:32]))
}

// ---------------------------------------------------------------- tasks

func taskKey(taskID string) []byte {
	return append(types.TaskKeyPrefix, []byte(taskID)...)
}

// SetTask stores a task.
func (k Keeper) SetTask(ctx sdk.Context, task *types.ThoughtTask) {
	bz, err := k.cdc.Marshal(task)
	if err != nil {
		panic(err)
	}
	if err := k.store(ctx).Set(taskKey(task.TaskId), bz); err != nil {
		panic(err)
	}
}

// GetTask returns a task by id, or nil.
func (k Keeper) GetTask(ctx sdk.Context, taskID string) *types.ThoughtTask {
	bz, err := k.store(ctx).Get(taskKey(taskID))
	if err != nil || bz == nil {
		return nil
	}
	var task types.ThoughtTask
	if err := k.cdc.Unmarshal(bz, &task); err != nil {
		panic(err)
	}
	return &task
}

// HasTask reports whether a task exists.
func (k Keeper) HasTask(ctx sdk.Context, taskID string) bool {
	return k.GetTask(ctx, taskID) != nil
}

// GetAllTasks returns every task, ordered by task id.
// NOTE: the end bound must be the prefix end (0x02), not nil:
// a nil end iterates to the end of the whole store, including the
// 0x04/0x05 counter keys whose 8 zero bytes fail proto unmarshal.
func (k Keeper) GetAllTasks(ctx sdk.Context) []*types.ThoughtTask {
	store := k.store(ctx)
	it, err := store.Iterator(types.TaskKeyPrefix, storetypes.PrefixEndBytes(types.TaskKeyPrefix))
	if err != nil {
		panic(err)
	}
	defer it.Close()
	var tasks []*types.ThoughtTask
	for ; it.Valid(); it.Next() {
		var task types.ThoughtTask
		if err := k.cdc.Unmarshal(it.Value(), &task); err != nil {
			panic(err)
		}
		tasks = append(tasks, &task)
	}
	return tasks
}

// ---------------------------------------------------------------- thinkers

func thinkerKey(addr string) []byte {
	return append(types.ThinkerKeyPrefix, []byte(addr)...)
}

// SetThinker stores a thinker.
func (k Keeper) SetThinker(ctx sdk.Context, th *types.Thinker) {
	bz, err := k.cdc.Marshal(th)
	if err != nil {
		panic(err)
	}
	if err := k.store(ctx).Set(thinkerKey(th.Address), bz); err != nil {
		panic(err)
	}
}

// GetThinker returns a thinker by address, or nil.
func (k Keeper) GetThinker(ctx sdk.Context, addr string) *types.Thinker {
	bz, err := k.store(ctx).Get(thinkerKey(addr))
	if err != nil || bz == nil {
		return nil
	}
	var th types.Thinker
	if err := k.cdc.Unmarshal(bz, &th); err != nil {
		panic(err)
	}
	return &th
}

// GetAllThinkers returns every registered thinker (used by the dao
// module's fee share: the share goes to staked thinkers, pro-rata
// by stake).
func (k Keeper) GetAllThinkers(ctx sdk.Context) []*types.Thinker {
	store := k.store(ctx)
	it, err := store.Iterator(types.ThinkerKeyPrefix, storetypes.PrefixEndBytes(types.ThinkerKeyPrefix))
	if err != nil {
		panic(err)
	}
	defer it.Close()
	var thinkers []*types.Thinker
	for ; it.Valid(); it.Next() {
		var th types.Thinker
		if err := k.cdc.Unmarshal(it.Value(), &th); err != nil {
			panic(err)
		}
		thinkers = append(thinkers, &th)
	}
	return thinkers
}

// ---------------------------------------------------------------- receipts

func receiptKey(thinker string, nonce int64) []byte {
	return append(types.ReceiptKeyPrefix, []byte(fmt.Sprintf("%s/%d", thinker, nonce))...)
}

// SetReceipt stores an accepted receipt (the replay set).
func (k Keeper) SetReceipt(ctx sdk.Context, r *types.Receipt) {
	bz, err := k.cdc.Marshal(r)
	if err != nil {
		panic(err)
	}
	if err := k.store(ctx).Set(receiptKey(r.Thinker, r.Nonce), bz); err != nil {
		panic(err)
	}
}

// GetReceipt returns an accepted receipt by thinker + nonce, or nil.
func (k Keeper) GetReceipt(ctx sdk.Context, thinker string, nonce int64) *types.Receipt {
	bz, err := k.store(ctx).Get(receiptKey(thinker, nonce))
	if err != nil || bz == nil {
		return nil
	}
	var r types.Receipt
	if err := k.cdc.Unmarshal(bz, &r); err != nil {
		panic(err)
	}
	return &r
}

// HasReceipt reports whether a receipt (thinker, nonce) was already accepted.
func (k Keeper) HasReceipt(ctx sdk.Context, thinker string, nonce int64) bool {
	return k.GetReceipt(ctx, thinker, nonce) != nil
}

// ---------------------------------------------------------------- counters

func intKey(key []byte) []byte { return key }

// GetTotalMinted returns the total minted so far, in unu.
func (k Keeper) GetTotalMinted(ctx sdk.Context) int64 {
	bz, err := k.store(ctx).Get(types.TotalMintedKey)
	if err != nil || bz == nil {
		return 0
	}
	return int64(binary.BigEndian.Uint64(bz))
}

// SetTotalMinted stores the total minted, in unu.
func (k Keeper) SetTotalMinted(ctx sdk.Context, v int64) {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, uint64(v))
	if err := k.store(ctx).Set(types.TotalMintedKey, bz); err != nil {
		panic(err)
	}
}

// GetReceiptCount returns the number of accepted receipts.
func (k Keeper) GetReceiptCount(ctx sdk.Context) int64 {
	bz, err := k.store(ctx).Get(types.ReceiptCountKey)
	if err != nil || bz == nil {
		return 0
	}
	return int64(binary.BigEndian.Uint64(bz))
}

// SetReceiptCount stores the accepted-receipt count.
func (k Keeper) SetReceiptCount(ctx sdk.Context, v int64) {
	bz := make([]byte, 8)
	binary.BigEndian.PutUint64(bz, uint64(v))
	if err := k.store(ctx).Set(types.ReceiptCountKey, bz); err != nil {
		panic(err)
	}
}

// ---------------------------------------------------------------- core conversion

// toCoreTask converts a proto task to the core's task type.
func toCoreTask(t *types.ThoughtTask) *core.ThoughtTask {
	return &core.ThoughtTask{
		TaskID:  t.TaskId,
		ModelID: t.ModelId,
		Inputs:  t.Inputs,
		Payer:   t.Payer,
		Reward:  t.Reward,
	}
}

// toCoreReceipt converts a proto receipt to the core's receipt type.
func toCoreReceipt(r *types.Receipt) *core.Receipt {
	return &core.Receipt{
		TaskID:       r.TaskId,
		ModelID:      r.ModelId,
		InputCommit:  r.InputCommit,
		OutputCommit: r.OutputCommit,
		Output:       r.Output,
		Thinker:      r.Thinker,
		Nonce:        r.Nonce,
		Payer:        r.Payer,
		Reward:       r.Reward,
		Flops:        r.Flops,
		Signature:    r.Signature,
	}
}
