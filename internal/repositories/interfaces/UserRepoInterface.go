package interfaces

import "github.com/akhilnasimk/Billsplitter/internal/models"

type UserRepository interface {
	Create(*models.User) error
	GetByID(uint) (*models.User, error)
	GetAll() ([]models.User, error)
}
