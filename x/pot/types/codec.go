package types

import (
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

// RegisterInterfaces registers the pot module's message and query
// types with the interface registry.
func RegisterInterfaces(registry codectypes.InterfaceRegistry) {
	registry.RegisterImplementations(
		(*sdk.Msg)(nil),
		&MsgRegisterThinker{},
		&MsgSubmitTask{},
		&MsgSubmitReceipt{},
		&MsgStake{},
	)
	msgservice.RegisterMsgServiceDesc(registry, &_Msg_serviceDesc)
}

// RegisterLegacyAminoCodec registers the pot module's types on the
// amino codec (used by legacy amino JSON signing).
func RegisterLegacyAminoCodec(cdc *codec.LegacyAmino) {
	cdc.RegisterConcrete(&MsgRegisterThinker{}, "nuchain/pot/MsgRegisterThinker", nil)
	cdc.RegisterConcrete(&MsgSubmitTask{}, "nuchain/pot/MsgSubmitTask", nil)
	cdc.RegisterConcrete(&MsgSubmitReceipt{}, "nuchain/pot/MsgSubmitReceipt", nil)
	cdc.RegisterConcrete(&MsgStake{}, "nuchain/pot/MsgStake", nil)
}
