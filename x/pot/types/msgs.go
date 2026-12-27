package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ValidateBasic and GetSigners make the generated message types
// satisfy sdk.Msg (v0.50: proto.Message + ValidateBasic +
// GetSigners).

// ValidateBasic for MsgRegisterThinker.
func (m *MsgRegisterThinker) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(m.Creator); err != nil {
		return err
	}
	if m.PubkeyHex == "" {
		return ErrBadPubkey
	}
	return nil
}

// GetSigners for MsgRegisterThinker.
func (m *MsgRegisterThinker) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(m.Creator)
	return []sdk.AccAddress{addr}
}

// ValidateBasic for MsgSubmitTask.
func (m *MsgSubmitTask) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(m.Creator); err != nil {
		return err
	}
	if m.TaskId == "" {
		return ErrUnknownTask
	}
	if m.Reward < 1 || m.Reward > StartRewardNu {
		return ErrBadReward
	}
	return nil
}

// GetSigners for MsgSubmitTask.
func (m *MsgSubmitTask) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(m.Creator)
	return []sdk.AccAddress{addr}
}

// ValidateBasic for MsgSubmitReceipt.
func (m *MsgSubmitReceipt) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(m.Creator); err != nil {
		return err
	}
	if m.Receipt == nil {
		return ErrUnknownTask
	}
	if m.Receipt.Thinker != m.Creator {
		return ErrThinkerMismatch
	}
	return nil
}

// GetSigners for MsgSubmitReceipt.
func (m *MsgSubmitReceipt) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(m.Creator)
	return []sdk.AccAddress{addr}
}

// ValidateBasic for MsgStake.
func (m *MsgStake) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(m.Creator); err != nil {
		return err
	}
	if m.Amount <= 0 {
		return ErrInsufficientStake
	}
	return nil
}

// GetSigners for MsgStake.
func (m *MsgStake) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(m.Creator)
	return []sdk.AccAddress{addr}
}
