package types

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	pottypes "github.com/nuchain/nuchain/x/pot/types"
)

// BankKeeper is the minimal bank interface the dao module needs.
// (The SDK bank keeper's methods take context.Context in v0.50;
// sdk.Context satisfies it.)
type BankKeeper interface {
	// SendCoinsFromAccountToModule moves coins from an account to a
	// module account (used to lock tokens).
	SendCoinsFromAccountToModule(ctx context.Context, senderAddr sdk.AccAddress, recipientModule string, amt sdk.Coins) error
	// SendCoinsFromModuleToAccount moves coins from a module account
	// to an account (used to unlock tokens and pay fee shares).
	SendCoinsFromModuleToAccount(ctx context.Context, senderModule string, recipientAddr sdk.AccAddress, amt sdk.Coins) error
	// SendCoinsFromModuleToModule moves coins between module
	// accounts (used to take the fee share from the fee collector).
	SendCoinsFromModuleToModule(ctx context.Context, senderModule, recipientModule string, amt sdk.Coins) error
	// MintCoins mints new coins into a module account (used for the
	// one-time treasury allocation and the work mint).
	MintCoins(ctx context.Context, moduleName string, amt sdk.Coins) error
	// GetBalance returns one balance of an account.
	GetBalance(ctx context.Context, addr sdk.AccAddress, denom string) sdk.Coin
}

// PotKeeper is the minimal pot interface the dao module needs for
// the fee share (TOKENOMICS.md hardening rule 4): the share of
// collected tx fees goes to staked thinkers, pro-rata by stake.
type PotKeeper interface {
	// GetAllThinkers returns every registered thinker (with stake).
	GetAllThinkers(ctx sdk.Context) []*pottypes.Thinker
}
