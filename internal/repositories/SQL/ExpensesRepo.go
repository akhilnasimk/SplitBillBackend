package sql

import (
	"github.com/akhilnasimk/Billsplitter/internal/dto"
	"github.com/akhilnasimk/Billsplitter/internal/models"
	"github.com/akhilnasimk/Billsplitter/internal/repositories/interfaces"
	"gorm.io/gorm"
)

type expenseRepository struct {
	db *gorm.DB
}

func NewExpenseRepository(db *gorm.DB) interfaces.ExpenseRepository {
	return &expenseRepository{db: db}
}

func (r *expenseRepository) Create(expense *models.Expense) error {
	return r.db.Create(expense).Error
}

func (r *expenseRepository) CreateSplits(splits []models.ExpenseSplit) error {
	return r.db.Create(&splits).Error
}

func (r *expenseRepository) GetGroupMemberIDs(groupID uint) ([]uint, error) {
	var userIDs []uint

	err := r.db.
		Table("group_members").
		Where("group_id = ?", groupID).
		Pluck("user_id", &userIDs).
		Error

	return userIDs, err
}

func (r *expenseRepository) GetBalancesWithUsers(userID uint) ([]dto.UserBalanceRow, error) {

	var rows []dto.UserBalanceRow

	err := r.db.Raw(`
		SELECT
			CASE
				WHEN e.user_id = ? THEN es.user_id
				ELSE e.user_id
			END AS other_user_id,

			u.name AS name,

			SUM(
				CASE
					WHEN e.user_id = ? THEN es.amount_owed
					ELSE -es.amount_owed
				END
			) AS amount

		FROM expense_splits es
		JOIN expenses e ON e.id = es.expense_id
		JOIN users u ON u.id = (
			CASE
				WHEN e.user_id = ? THEN es.user_id
				ELSE e.user_id
			END
		)

		WHERE
			(es.user_id = ? OR e.user_id = ?)
			AND es.user_id != e.user_id

		GROUP BY other_user_id, u.name
	`, userID, userID, userID, userID, userID).Scan(&rows).Error

	return rows, err
}
