package models

import "gorm.io/gorm"

type GroupMembers struct {
	gorm.Model

	GroupID uint
	Group   Group `gorm:"foreignKey:GroupID"`

	UserID uint
	User   User `gorm:"foreignKey:UserID"`
}