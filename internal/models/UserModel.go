package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model

	Email string `gorm:"unique;not null"`
	Name  string `gorm:"not null"`

	Groups        []Group        `gorm:"many2many:group_members;"`
	Expenses      []Expense      `gorm:"foreignKey:UserID"`
	ExpenseSplits []ExpenseSplit `gorm:"foreignKey:UserID"`
}
