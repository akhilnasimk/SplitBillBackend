package interfaces

import (
	"github.com/akhilnasimk/Billsplitter/internal/dto"
	"github.com/akhilnasimk/Billsplitter/internal/models"
)

type ExpenseRepository interface {
	Create(expense *models.Expense) error
	CreateSplits(splits []models.ExpenseSplit) error
	GetGroupMemberIDs(groupID uint) ([]uint, error)
	GetBalancesWithUsers(userID uint) ([]dto.UserBalanceRow, error)
}
