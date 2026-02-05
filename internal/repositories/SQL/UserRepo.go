package sql

import (
	"github.com/akhilnasimk/Billsplitter/internal/models"
	"github.com/akhilnasimk/Billsplitter/internal/repositories/interfaces"
	"gorm.io/gorm"
)

//user repo is impliment with userRepoInterface --- with functions
//create -- crete a new user
//GetbyId -- get user by id with possible group and possible expences
//Getall -- all users for testing purpose only

type userRepository struct {
	db *gorm.DB
}

func CreateNewUserRepo(db *gorm.DB) interfaces.UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *userRepository) GetByID(id uint) (*models.User, error) {
	var user models.User

	err := r.db.
		Preload("Groups").
		Preload("Expenses").
		Preload("ExpenseSplits").
		First(&user, id).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) GetAll() ([]models.User, error) {
	var users []models.User

	err := r.db.
		Preload("Groups").
		Find(&users).Error

	if err != nil {
		return nil, err
	}

	return users, nil
}
