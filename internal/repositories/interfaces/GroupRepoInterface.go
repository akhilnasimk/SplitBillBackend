package interfaces

import "github.com/akhilnasimk/Billsplitter/internal/models"

type GroupRepository interface {
	Create( *models.Group) error
	FindAll( *[]models.Group) error
	FindByID( uint,  *models.Group) error
}
