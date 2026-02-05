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

// implimentation part
type UserService interface {
	CreateUser(dto.CreateUserRequest) (*dto.SingleUserResponse, error)
	GetUserByID(uint) (*dto.SingleUserResponse, error)
	GetAllUsers() (*dto.AllUserResponse, error)
}

type userService struct {
	userRepo interfaces.UserRepository
}

func CreateNewUserService(repo interfaces.UserRepository) UserService {
	return &userService{
		userRepo: repo,
	}
}

// funtion to impliment
func (s *userService) CreateUser(req dto.CreateUserRequest) (*dto.SingleUserResponse, error) {
	//VAlidation
	if strings.TrimSpace(req.Email) == "" {
		return nil, errors.New("email is required")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("name is required")
	}

	//Create model
	user := models.User{
		Email: req.Email,
		Name:  req.Name,
	}

	err := s.userRepo.Create(&user)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return nil, errors.New("email already exists")
		}
		return nil, err
	}

	//respomse
	resp := &dto.SingleUserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}

	return resp, nil
}

func (s *userService) GetUserByID(id uint) (*dto.SingleUserResponse, error) {
	if id == 0 {
		return nil, errors.New("invalid user id")
	}

	user, err := s.userRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	groups := make([]dto.UserGroupResponse, 0, len(user.Groups))
	for _, g := range user.Groups {
		groups = append(groups, dto.UserGroupResponse{
			ID:   g.ID,
			Name: g.Name,
		})
	}

	resp := &dto.SingleUserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		Groups:    groups,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}

	return resp, nil
}

func (s *userService) GetAllUsers() (*dto.AllUserResponse, error) {
	users, err := s.userRepo.GetAll()
	if err != nil {
		return nil, err
	}

	result := make([]dto.SingleUserResponse, 0, len(users))

	for _, user := range users {
		groups := make([]dto.UserGroupResponse, 0, len(user.Groups))
		for _, g := range user.Groups {
			groups = append(groups, dto.UserGroupResponse{
				ID:   g.ID,
				Name: g.Name,
			})
		}

		result = append(result, dto.SingleUserResponse{
			ID:        user.ID,
			Email:     user.Email,
			Name:      user.Name,
			Groups:    groups,
			CreatedAt: user.CreatedAt.Format(time.RFC3339),
		})
	}

	return &dto.AllUserResponse{
		Users: result,
	}, nil
}
