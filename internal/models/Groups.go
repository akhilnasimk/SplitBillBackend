package models

import (
	"gorm.io/gorm"
)

type Group struct {
	gorm.Model

	Name string `gorm:"not null"`

	Users    []User    `gorm:"many2many:group_members;"`
	Expenses []Expense `gorm:"foreignKey:GroupID"`
}