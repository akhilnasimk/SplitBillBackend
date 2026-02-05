package controllers

import (
	"net/http"
	"strconv"

	"github.com/akhilnasimk/Billsplitter/internal/dto"
	"github.com/akhilnasimk/Billsplitter/internal/services"
	"github.com/gin-gonic/gin"
)

type ExpenseController struct {
	expenseService services.ExpenseService
}

func NewExpenseController(expenseService services.ExpenseService) *ExpenseController {
	return &ExpenseController{expenseService}
}

func (c *ExpenseController) CreateExpense(ctx *gin.Context) {
	var req dto.CreateExpenseRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userID := req.UserID

	if err := c.expenseService.CreateExpense(userID, req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "expense created successfully",
	})
}

func (c *ExpenseController) GetBalances(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(400, gin.H{"error": "invalid user id"})
		return
	}

	data, err := c.expenseService.GetUserBalances(uint(id))
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, data)
}
