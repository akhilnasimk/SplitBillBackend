package interfaces

import "github.com/akhilnasimk/Billsplitter/internal/models"

type GroupMemberRepository interface {
	UserExists(userID uint) bool
	GroupExists(groupID uint) bool
	IsMember(groupID, userID uint) bool

	AddMember(member *models.GroupMembers) error
	RemoveMember(groupID, userID uint) error
}
