package DB

import (
	"log"

	"github.com/akhilnasimk/Billsplitter/internal/models"
	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.User{},
		&models.Group{},
		&models.GroupMembers{},
		&models.Expense{},
		&models.ExpenseSplit{},
	)
	if err != nil {
		log.Fatal("migration failed:", err)
	}
}
