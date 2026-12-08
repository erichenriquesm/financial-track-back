package usecase

import (
	"errors"
	"financial-track/model"
	"financial-track/repository"
	"time"

	"github.com/google/uuid"
)

type ExpenseUseCase struct {
	repo *repository.ExpenseRepository
}

func NewExpenseUseCase(repo *repository.ExpenseRepository) *ExpenseUseCase {
	return &ExpenseUseCase{repo: repo}
}

func (e *ExpenseUseCase) CreateExpense(userID string, input model.CreateExpenseInput) (model.Expense, error) {
	if input.Amount <= 0 {
		return model.Expense{}, errors.New("invalid amount")
	}
	if input.Description == "" {
		return model.Expense{}, errors.New("description cannot be empty")
	}

	ownerID, err := uuid.Parse(userID)
	if err != nil {
		return model.Expense{}, errors.New("invalid user id")
	}

	expense := model.Expense{
		UserID:        ownerID,
		Amount:        input.Amount,
		Description:   input.Description,
		TransactionAt: input.TransactionAt.ToTime(),
		Category:      input.Category,
	}

	if err := e.repo.Create(&expense); err != nil {
		return model.Expense{}, err
	}
	return expense, nil
}

func (e *ExpenseUseCase) GetMensalSummary(userID string, startDate, endDate time.Time, page, pageSize int) (model.PagedSummary, error) {
	ownerID, err := uuid.Parse(userID)
	if err != nil {
		return model.PagedSummary{}, errors.New("invalid user id")
	}
	return e.repo.GetSummary(ownerID, startDate, endDate, page, pageSize)
}
