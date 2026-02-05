package services

import (
	"errors"
	"strings"
	"time"

	"github.com/akhilnasimk/Billsplitter/internal/dto"
	"github.com/akhilnasimk/Billsplitter/internal/models"
	"github.com/akhilnasimk/Billsplitter/internal/repositories/interfaces"
	"gorm.io/gorm"
)

type GroupService interface {
	CreateGroup(req dto.CreateGroupRequest) (*dto.SingleGroupResponse, error)
	GetAllGroups() (*dto.AllGroupsResponse, error)
	GetGroupByID(id uint) (*dto.SingleGroupResponse, error)
}

type groupService struct {
	groupRepo interfaces.GroupRepository
}

func NewGroupService(groupRepo interfaces.GroupRepository) GroupService {
	return &groupService{groupRepo: groupRepo}
}

func (s *groupService) CreateGroup(req dto.CreateGroupRequest) (*dto.SingleGroupResponse, error) {
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("name is required")
	}
	group := models.Group{
		Name: req.Name,
	}

	if err := s.groupRepo.Create(&group); err != nil {
		return nil, err
	}

	return &dto.SingleGroupResponse{
		ID:        group.ID,
		Name:      group.Name,
		Users:     []dto.GroupUserResponse{},
		CreatedAt: group.CreatedAt.Format(time.RFC3339),
	}, nil
}

func (s *groupService) GetAllGroups() (*dto.AllGroupsResponse, error) {
	var groups []models.Group

	if err := s.groupRepo.FindAll(&groups); err != nil {
		return nil, err
	}

	var response dto.AllGroupsResponse

	for _, g := range groups {
		var users []dto.GroupUserResponse
		for _, u := range g.Users {
			users = append(users, dto.GroupUserResponse{
				ID:    u.ID,
				Email: u.Email,
				Name:  u.Name,
			})
		}

		response.Groups = append(response.Groups, dto.SingleGroupResponse{
			ID:        g.ID,
			Name:      g.Name,
			Users:     users,
			CreatedAt: g.CreatedAt.Format(time.RFC3339),
		})
	}

	return &response, nil
}

func (s *groupService) GetGroupByID(id uint) (*dto.SingleGroupResponse, error) {
	var group models.Group

	if err := s.groupRepo.FindByID(id, &group); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("group not found")
		}
		return nil, err
	}

	var users []dto.GroupUserResponse
	for _, u := range group.Users {
		users = append(users, dto.GroupUserResponse{
			ID:    u.ID,
			Email: u.Email,
			Name:  u.Name,
		})
	}

	return &dto.SingleGroupResponse{
		ID:        group.ID,
		Name:      group.Name,
		Users:     users,
		CreatedAt: group.CreatedAt.Format(time.RFC3339),
	}, nil
}
