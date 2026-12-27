package types

import (
	"errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ModuleName is the Proof of Thought module name.
const ModuleName = "pot"

// StoreKey is the module's KV store key.
const StoreKey = ModuleName

// RouterKey is the module's message router key.
const RouterKey = ModuleName

// Denom is the Nu coin base denom. 1 $NU = 1,000,000 unu.
const Denom = "unu"

// UnuPerNu is the number of unu in one $NU coin.
const UnuPerNu = 1_000_000

// StartRewardNu is the coin reward per verified thought in era 0.
const StartRewardNu = 10

// MaxSupplyNu is the Nu coin hard cap (210,000,000).
const MaxSupplyNu = 210_000_000

// SlashUnu is the stake slashed per fraudulent receipt (10 $NU).
const SlashUnu = 10 * UnuPerNu

// MinStakeUnu is the minimum stake a thinker must hold to submit
// receipts (100 $NU).
const MinStakeUnu = 100 * UnuPerNu

// ModuleAddress is the module account address (the pot module
// account mints rewards and holds stakes).
func ModuleAddress() sdk.AccAddress {
	return sdk.AccAddress([]byte(ModuleName))
}

// Store prefixes.
var (
	// TaskKeyPrefix -> task_id -> ThoughtTask (proto).
	TaskKeyPrefix = []byte{0x01}
	// ReceiptKeyPrefix -> thinker address + "|" + nonce -> Receipt (proto).
	ReceiptKeyPrefix = []byte{0x02}
	// ThinkerKeyPrefix -> address -> Thinker (proto).
	ThinkerKeyPrefix = []byte{0x03}
	// TotalMintedKey -> total minted, in unu (int64, big-endian).
	TotalMintedKey = []byte{0x04}
	// ReceiptCountKey -> number of accepted receipts (int64).
	ReceiptCountKey = []byte{0x05}
)

// Errors.
var (
	ErrUnknownTask      = errors.New("unknown task")
	ErrNoPayer          = errors.New("no payer: thought has no paying task")
	ErrModelMismatch    = errors.New("model mismatch")
	ErrFlopMismatch     = errors.New("flop count mismatch")
	ErrInputCommit      = errors.New("input commitment mismatch")
	ErrOutputCommit     = errors.New("output commitment mismatch")
	ErrWrongOutput      = errors.New("output wrong: recomputation disagrees")
	ErrBadSignature     = errors.New("bad signature")
	ErrLegacySignature  = errors.New("legacy signature scheme (not Ed25519)")
	ErrReplay           = errors.New("nonce already used (replay)")
	ErrNoPubkey         = errors.New("no public key registered for thinker")
	ErrCapExceeded      = errors.New("would exceed the 210,000,000 $NU cap")
	ErrInsufficientStake = errors.New("thinker stake below the 100 $NU minimum")
	ErrTaskExists       = errors.New("task already exists")
	ErrBadReward        = errors.New("task reward must be between 1 and 10 $NU")
	ErrBadPubkey        = errors.New("public key must be 32-byte Ed25519, hex-encoded")
	ErrThinkerMismatch  = errors.New("receipt thinker must equal the message signer")
	ErrUnknownThinker   = errors.New("thinker not registered")
)
