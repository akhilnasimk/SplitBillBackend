package services

import (
	"errors"

	"github.com/akhilnasimk/Billsplitter/internal/dto"
	"github.com/akhilnasimk/Billsplitter/internal/enums"
	"github.com/akhilnasimk/Billsplitter/internal/models"
	"github.com/akhilnasimk/Billsplitter/internal/repositories/interfaces"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ExpenseService interface {
	CreateExpense(userID uint, req dto.CreateExpenseRequest) error
	GetUserBalances(userID uint) ([]dto.UserBalanceResponse, error)
}

type expenseService struct {
	db          *gorm.DB
	expenseRepo interfaces.ExpenseRepository
}

func NewExpenseService(db *gorm.DB, expenseRepo interfaces.ExpenseRepository) ExpenseService {
	return &expenseService{
		db:          db,
		expenseRepo: expenseRepo,
	}
}

func (s *expenseService) CreateExpense(userID uint, req dto.CreateExpenseRequest) error {

	return s.db.Transaction(func(tx *gorm.DB) error { //using transaction for the daata consistency between expense and split

		// Create expense
		expense := models.Expense{
			Description: req.Description,
			Amount:      req.Amount,
			SplitType:   req.SplitType,
			UserID:      userID,
			GroupID:     req.GroupID,
		}

		if err := tx.Create(&expense).Error; err != nil {
			return err
		}

		var splits []models.ExpenseSplit

		// Split logic --  checking what kind of split
		switch req.SplitType {

		// EQUAL SPLIT
		case enums.SplitEqual:
			//explaining my logic
			//find the number of members in the group to split eaqualy
			memberIDs, err := s.expenseRepo.GetGroupMemberIDs(req.GroupID)
			if err != nil {
				return err
			}
			//if 0 members it is not possible
			if len(memberIDs) == 0 {
				return errors.New("no group members found")
			}
			//finding amount to split
			share := decimal.
				NewFromFloat(req.Amount).
				Div(decimal.NewFromInt(int64(len(memberIDs))))

			for _, uid := range memberIDs { //setting each to the split array
				splits = append(splits, models.ExpenseSplit{
					ExpenseID:  expense.ID,
					UserID:     uid,
					AmountOwed: share,
				})
			}

		// EXACT SPLIT
		case enums.SplitExact:
			var total float64

			for _, s := range req.Splits { //tootaling the split amount
				total += s.Value
			}

			if total != req.Amount { //checking ig ghe total amount matched with the manually given split if notthrow error
				return errors.New("exact split total does not match expense amount")
			}

			for _, s := range req.Splits { // directly set the amount
				splits = append(splits, models.ExpenseSplit{
					ExpenseID:  expense.ID,
					UserID:     s.UserID,
					AmountOwed: decimal.NewFromFloat(s.Value),
				})
			}

		// PERCENTAGE SPLIT
		case enums.SplitPercentage:
			var percentTotal float64

			for _, s := range req.Splits { //collecting the total percentile to check if it is 100 or not
				percentTotal += s.Value
			}

			if percentTotal != 100 { //if not it is a false req
				return errors.New("percentage split must total 100")
			}

			total := decimal.NewFromFloat(req.Amount) //convert total to float

			for _, s := range req.Splits { //set the each amount based on the percentile each usr id got
				owed := total.
					Mul(decimal.NewFromFloat(s.Value)).
					Div(decimal.NewFromInt(100))

				splits = append(splits, models.ExpenseSplit{
					ExpenseID:  expense.ID,
					UserID:     s.UserID,
					AmountOwed: owed,
				})
			}

		default:
			return errors.New("invalid split type")
		}

		return tx.Create(&splits).Error //create the split
	})
}

func (s *expenseService) GetUserBalances(userID uint) ([]dto.UserBalanceResponse, error) {

	rows, err := s.expenseRepo.GetBalancesWithUsers(userID)
	if err != nil {
		return nil, err
	}

	resp := make([]dto.UserBalanceResponse, 0, len(rows))

	for _, r := range rows {
		if r.Amount.IsZero() {
			continue
		}

		resp = append(resp, dto.UserBalanceResponse{
			UserID:  r.OtherUserID,
			Name:    r.Name,
			Balance: r.Amount.StringFixed(2),
		})
	}

	return resp, nil
}
