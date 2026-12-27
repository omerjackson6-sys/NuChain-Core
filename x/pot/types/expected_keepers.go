package types

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// BankKeeper is the minimal bank interface the pot module needs.
// (The SDK bank keeper's methods take context.Context in v0.50;
// sdk.Context satisfies it.)
type BankKeeper interface {
	// SendCoinsFromAccountToModule moves coins from an account to a
	// module account (used for staking).
	SendCoinsFromAccountToModule(ctx context.Context, senderAddr sdk.AccAddress, recipientModule string, amt sdk.Coins) error
	// SendCoinsFromModuleToAccount moves coins from a module account
	// to an account (used to pay rewards).
	SendCoinsFromModuleToAccount(ctx context.Context, senderModule string, recipientAddr sdk.AccAddress, amt sdk.Coins) error
	// MintCoins mints new coins into a module account (used to mint
	// the $NU reward).
	MintCoins(ctx context.Context, moduleName string, amt sdk.Coins) error
	// GetBalance returns one balance of an account.
	GetBalance(ctx context.Context, addr sdk.AccAddress, denom string) sdk.Coin
}

// DaoKeeper is the minimal dao interface the pot module needs.
// When a receipt verifies, the pot module asks the dao keeper to
// mint the thinker's Nu token reward (mint = mint_per_flop x
// FLOPs). The interface uses only primitives so pot/types never
// imports dao/types (no import cycle: dao/types imports pot/types
// for the fee share's thinker list).
type DaoKeeper interface {
	// MintForWork mints Nu tokens (unut) to a thinker for verified
	// work. Called only from SubmitReceipt, after verification.
	MintForWork(ctx sdk.Context, thinker string, flops int64) error
}
