package models

import (
	"github.com/akhilnasimk/Billsplitter/internal/enums"
	"gorm.io/gorm"
)

type Expense struct {
	gorm.Model

	Description string  `gorm:"not null"`
	Amount      float64 `gorm:"not null"`

	SplitType enums.SplitOption `gorm:"type:varchar(20);not null"`

	UserID uint
	User   User `gorm:"foreignKey:UserID"`

	GroupID uint
	Group   Group `gorm:"foreignKey:GroupID"`

	Splits []ExpenseSplit `gorm:"foreignKey:ExpenseID"`
}
