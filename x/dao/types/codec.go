package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

// RegisterInterfaces registers the dao module's message and query
// types with the interface registry.
func RegisterInterfaces(registry codectypes.InterfaceRegistry) {
	registry.RegisterImplementations(
		(*sdk.Msg)(nil),
		&MsgLockTokens{},
		&MsgUnlockTokens{},
		&MsgSubmitProposal{},
		&MsgVote{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}

// RegisterLegacyAminoCodec registers the dao module's types on the
// amino codec (used by legacy amino JSON signing).
func RegisterLegacyAminoCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgLockTokens{}, "nuchain/dao/MsgLockTokens", nil)
	cdc.RegisterConcrete(&MsgUnlockTokens{}, "nuchain/dao/MsgUnlockTokens", nil)
	cdc.RegisterConcrete(&MsgSubmitProposal{}, "nuchain/dao/MsgSubmitProposal", nil)
	cdc.RegisterConcrete(&MsgVote{}, "nuchain/dao/MsgVote", nil)
}
