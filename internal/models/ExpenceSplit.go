package models

import (
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ExpenseSplit struct {
	gorm.Model

	ExpenseID uint
	Expense   Expense `gorm:"foreignKey:ExpenseID"`

	UserID uint
	User   User `gorm:"foreignKey:UserID"`

	AmountOwed decimal.Decimal `gorm:"type:decimal(10,2);not null"`
}
