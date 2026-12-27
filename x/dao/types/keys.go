package types

import (
	"errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)

// ModuleName is the DAO module name. It is "dao", not "gov":
// the SDK's built-in gov module is a different thing (and is not
// wired in this dev app), and the NuChain DAO is the Nu token
// governance module defined by TOKENOMICS.md.
const ModuleName = "dao"

// StoreKey is the module's KV store key.
const StoreKey = ModuleName

// RouterKey is the module's message router key.
const RouterKey = ModuleName

// Denom is the Nu token base denom. 1 Nu token = 1,000,000 unut.
// Distinct from the Nu coin denom "unu" (1 $NU = 1,000,000 unu).
const Denom = "unut"

// UnutPerToken is the number of unut in one Nu token.
const UnutPerToken = 1_000_000

// ----------------------------------------------------------------
// DEV DEFAULTS — open design numbers (TOKENOMICS.md "Open
// questions"). None of these is the user's decision; they are
// sensible dev values for the local run, recorded here and in the
// README so they can be changed in one place when he decides.
// ----------------------------------------------------------------

// DefaultTreasuryAllocationUnut is the one small, public genesis
// allocation to the DAO treasury only (10 Nu tokens). No founder
// allocation, no private sale, no airdrop; never repeated.
const DefaultTreasuryAllocationUnut = 10_000_000

// DefaultMintPerFlop is the Nu token mint rate: unut minted per
// FLOP of verified work (mint = rate x FLOPs). 10,000 unut/FLOP
// means an 8-FLOP demo thought mints 80,000 unut (0.08 tokens).
const DefaultMintPerFlop = 10_000

// DefaultFeeSharePct is the percent of collected tx fees (unu)
// routed to staked thinkers each block (TOKENOMICS.md hardening
// rule 4: token gas fees flow to thinkers).
const DefaultFeeSharePct = 50

// DefaultVotingPeriodBlocks is the voting period for proposals,
// in blocks (~1 minute at ~1 block/sec on this dev chain).
const DefaultVotingPeriodBlocks = 60

// LockDurationsDays are the allowed lock durations, in days.
var LockDurationsDays = []int64{1, 7, 30, 90, 365}

// LockMultipliers maps a lock duration (days) to its voting-weight
// multiplier. Longer locks = more weight (TOKENOMICS.md
// distribution rule 3).
var LockMultipliers = map[int64]int64{
	1:   1,
	7:   2,
	30:  4,
	90:  6,
	365: 10,
}

// ProposalKindText is a text proposal (no on-chain effect).
const ProposalKindText = "text"

// ProposalKindParamChange is a proposal that changes a DAO
// parameter (currently only "mint_per_flop") when it passes.
const ProposalKindParamChange = "param_change"

// ParamMintPerFlop is the only parameter a param-change proposal
// can change in this milestone.
const ParamMintPerFlop = "mint_per_flop"

// ProposalStatusVoting is a proposal still in its voting period.
const ProposalStatusVoting = "voting"

// ProposalStatusPassed is a proposal that passed its tally.
const ProposalStatusPassed = "passed"

// ProposalStatusRejected is a proposal that failed its tally.
const ProposalStatusRejected = "rejected"

// VoteChoiceYes / No / Abstain are the vote choices.
const (
	VoteChoiceYes     = "yes"
	VoteChoiceNo      = "no"
	VoteChoiceAbstain = "abstain"
)

// ModuleAddress is the module account address (the DAO module
// account holds the treasury and mints work rewards). This MUST be
// authtypes.NewModuleAddress (the address-hash of the module name);
// sdk.AccAddress([]byte(ModuleName)) is a different address and
// was the cause of a treasury-query bug in the first build.
func ModuleAddress() sdk.AccAddress {
	return authtypes.NewModuleAddress(ModuleName)
}

// Store prefixes.
var (
	// ParamsKey -> module params (3x int64 big-endian).
	ParamsKey = []byte{0x00}
	// LockKeyPrefix -> lock id (8-byte BE) -> TokenLock (proto).
	LockKeyPrefix = []byte{0x01}
	// ProposalKeyPrefix -> proposal id (8-byte BE) -> Proposal (proto).
	ProposalKeyPrefix = []byte{0x02}
	// VoteKeyPrefix -> proposal id (8-byte BE) + voter -> Vote (proto).
	VoteKeyPrefix = []byte{0x03}
	// NextProposalIDKey -> next proposal id (uint64 big-endian).
	NextProposalIDKey = []byte{0x04}
	// NextLockIDKey -> next lock id (uint64 big-endian).
	NextLockIDKey = []byte{0x05}
	// TotalMintedKey -> total Nu tokens minted by work, in unut.
	TotalMintedKey = []byte{0x06}
	// InitializedKey -> 1 byte; set once the module is initialized
	// (genesis on a fresh chain, lazy init on the live dev chain).
	InitializedKey = []byte{0x07}
	// FeeShareDistributedKey -> total tx fees (unu) sent to thinkers.
	FeeShareDistributedKey = []byte{0x08}
)

// Errors.
var (
	ErrInvalidDuration  = errors.New("lock duration must be one of 1, 7, 30, 90, 365 days")
	ErrInvalidAmount    = errors.New("amount must be positive")
	ErrLockNotFound     = errors.New("lock not found")
	ErrNotLockOwner     = errors.New("only the lock owner can unlock it")
	ErrLockNotExpired   = errors.New("lock has not expired yet")
	ErrNoVotingWeight   = errors.New("no voting weight: lock Nu tokens first")
	ErrAlreadyVoted     = errors.New("already voted on this proposal")
	ErrProposalNotFound = errors.New("proposal not found")
	ErrProposalClosed   = errors.New("proposal voting period has ended")
	ErrInvalidChoice    = errors.New("vote choice must be yes, no, or abstain")
	ErrInvalidKind      = errors.New("proposal kind must be text or param_change")
	ErrInvalidParam     = errors.New("param_key must be mint_per_flop for a param-change proposal")
	ErrBadParamValue    = errors.New("param_value must be a positive integer")
	ErrEmptyTitle       = errors.New("proposal title must not be empty")
)
