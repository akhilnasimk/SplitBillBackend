package dto

import (
	"github.com/akhilnasimk/Billsplitter/internal/enums"
	"github.com/shopspring/decimal"
)

type CreateExpenseRequest struct {
	UserID      uint              `json:"user_id"`
	Description string            `json:"description"`
	Amount      float64           `json:"amount"`
	SplitType   enums.SplitOption `json:"split_type"`
	GroupID     uint              `json:"group_id"`

	// used for exact & percentage
	Splits []SplitInput `json:"splits,omitempty"`
}

type SplitInput struct {
	UserID uint    `json:"user_id"`
	Value  float64 `json:"value"` // amount OR percentage
}

type UserExpenseWithSplits struct {
	ExpenseID uint
	PayerID   uint
	Splits    []UserSplit
}

type UserSplit struct {
	UserID uint
	Amount decimal.Decimal
}

type UserBalanceRow struct {
	OtherUserID uint
	Name        string
	Amount      decimal.Decimal
	IsOwedToMe  bool
}

type UserBalanceResponse struct {
	UserID  uint   `json:"user_id"`
	Name    string `json:"name"`
	Balance string `json:"balance"`
}
