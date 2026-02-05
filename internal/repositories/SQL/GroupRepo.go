package sql

import (
	"github.com/akhilnasimk/Billsplitter/internal/models"
	"github.com/akhilnasimk/Billsplitter/internal/repositories/interfaces"
	"gorm.io/gorm"
)

type groupRepository struct {
	db *gorm.DB
}

func NewGroupRepository(db *gorm.DB) interfaces.GroupRepository {
	return &groupRepository{db: db}
}

func (r *groupRepository) Create(group *models.Group) error {
	return r.db.Create(group).Error
}

func (r *groupRepository) FindAll(groups *[]models.Group) error {
	return r.db.Preload("Users").Find(groups).Error
}

func (r *groupRepository) FindByID(id uint, group *models.Group) error {
	return r.db.Preload("Users").First(group, id).Error
}
