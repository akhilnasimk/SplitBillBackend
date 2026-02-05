package sql

import (
	"github.com/akhilnasimk/Billsplitter/internal/models"
	"github.com/akhilnasimk/Billsplitter/internal/repositories/interfaces"
	"gorm.io/gorm"
)

type groupMemberRepository struct {
	db *gorm.DB
}

func NewGroupMemberRepository(db *gorm.DB) interfaces.GroupMemberRepository {
	return &groupMemberRepository{db: db}
}

func (r *groupMemberRepository) UserExists(userID uint) bool {
	var count int64
	r.db.Model(&models.User{}).Where("id = ?", userID).Count(&count)
	return count > 0
}

func (r *groupMemberRepository) GroupExists(groupID uint) bool {
	var count int64
	r.db.Model(&models.Group{}).Where("id = ?", groupID).Count(&count)
	return count > 0
}

func (r *groupMemberRepository) IsMember(groupID, userID uint) bool {
	var count int64
	r.db.Model(&models.GroupMembers{}).
		Where("group_id = ? AND user_id = ?", groupID, userID).
		Count(&count)
	return count > 0
}

func (r *groupMemberRepository) AddMember(member *models.GroupMembers) error {
	return r.db.Create(member).Error
}

func (r *groupMemberRepository) RemoveMember(groupID, userID uint) error {
	return r.db.
		Unscoped().
		Where("group_id = ? AND user_id = ?", groupID, userID).
		Delete(&models.GroupMembers{}).
		Error
}
