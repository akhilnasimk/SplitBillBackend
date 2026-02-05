package services

import (
	"errors"

	"github.com/akhilnasimk/Billsplitter/internal/dto"
	"github.com/akhilnasimk/Billsplitter/internal/models"
	"github.com/akhilnasimk/Billsplitter/internal/repositories/interfaces"
)

// this add and remove service ensure that
//user only added only if user not in the group and the user and group exit
//only remove user when user is in the group

type GroupMemberService interface {
	AddUserToGroup(groupID uint, req dto.AddGroupMemberRequest) (*dto.GroupMemberResponse, error)
	RemoveUserFromGroup(groupID, userID uint) error
}

type groupMemberService struct {
	repo interfaces.GroupMemberRepository
}

func NewGroupMemberService(repo interfaces.GroupMemberRepository) GroupMemberService {
	return &groupMemberService{repo: repo}
}

func (s *groupMemberService) AddUserToGroup(groupID uint, req dto.AddGroupMemberRequest) (*dto.GroupMemberResponse, error) {

	if !s.repo.GroupExists(groupID) {
		return nil, errors.New("group not found")
	}

	if !s.repo.UserExists(req.UserID) {
		return nil, errors.New("user not found")
	}

	if s.repo.IsMember(groupID, req.UserID) {
		return nil, errors.New("user already in group")
	}

	member := models.GroupMembers{
		GroupID: groupID,
		UserID:  req.UserID,
	}

	if err := s.repo.AddMember(&member); err != nil {
		return nil, err
	}

	return &dto.GroupMemberResponse{
		GroupID: groupID,
		UserID:  req.UserID,
	}, nil
}

func (s *groupMemberService) RemoveUserFromGroup(groupID, userID uint) error {

	if !s.repo.IsMember(groupID, userID) {
		return errors.New("user not in group")
	}

	return s.repo.RemoveMember(groupID, userID)
}
