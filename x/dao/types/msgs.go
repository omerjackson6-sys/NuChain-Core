package types

import (
	"strconv"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ValidateBasic and GetSigners make the generated message types
// satisfy sdk.Msg (v0.50: proto.Message + ValidateBasic +
// GetSigners).

// ValidateBasic for MsgLockTokens.
func (m *MsgLockTokens) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(m.Creator); err != nil {
		return err
	}
	if m.AmountUnut <= 0 {
		return ErrInvalidAmount
	}
	if _, ok := LockMultipliers[m.DurationDays]; !ok {
		return ErrInvalidDuration
	}
	return nil
}

// GetSigners for MsgLockTokens.
func (m *MsgLockTokens) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(m.Creator)
	return []sdk.AccAddress{addr}
}

// ValidateBasic for MsgUnlockTokens.
func (m *MsgUnlockTokens) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(m.Creator); err != nil {
		return err
	}
	return nil
}

// GetSigners for MsgUnlockTokens.
func (m *MsgUnlockTokens) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(m.Creator)
	return []sdk.AccAddress{addr}
}

// ValidateBasic for MsgSubmitProposal.
func (m *MsgSubmitProposal) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(m.Creator); err != nil {
		return err
	}
	if m.Title == "" {
		return ErrEmptyTitle
	}
	switch m.Kind {
	case ProposalKindText:
	case ProposalKindParamChange:
		if m.ParamKey != ParamMintPerFlop {
			return ErrInvalidParam
		}
		v, err := strconv.ParseInt(m.ParamValue, 10, 64)
		if err != nil || v <= 0 {
			return ErrBadParamValue
		}
	default:
		return ErrInvalidKind
	}
	return nil
}

// GetSigners for MsgSubmitProposal.
func (m *MsgSubmitProposal) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(m.Creator)
	return []sdk.AccAddress{addr}
}

// ValidateBasic for MsgVote.
func (m *MsgVote) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(m.Creator); err != nil {
		return err
	}
	switch m.Choice {
	case VoteChoiceYes, VoteChoiceNo, VoteChoiceAbstain:
	default:
		return ErrInvalidChoice
	}
	return nil
}

// GetSigners for MsgVote.
func (m *MsgVote) GetSigners() []sdk.AccAddress {
	addr, _ := sdk.AccAddressFromBech32(m.Creator)
	return []sdk.AccAddress{addr}
}
