package repository

import (
	"financial-track/database"
	"financial-track/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ExpenseRepository struct{}

func NewExpenseRepository() *ExpenseRepository {
	return &ExpenseRepository{}
}

func (r *ExpenseRepository) Create(expense *model.Expense) error {
	return database.DB.Create(expense).Error
}

func (r *ExpenseRepository) GetSummary(userID uuid.UUID, startDate, endDate time.Time, page, pageSize int) (model.PagedSummary, error) {
	query := database.DB.Model(&model.Expense{}).
		Where("user_id = ? AND transaction_at BETWEEN ? AND ?", userID, startDate, endDate)

	var summary struct{ TotalAmount float64 }

	if err := query.Session(&gorm.Session{}).
		Select("COALESCE(SUM(amount), 0) AS total_amount").Find(&summary).Error; err != nil {
		return model.PagedSummary{}, err
	}

	var totalItems int64
	if err := query.Session(&gorm.Session{}).
		Count(&totalItems).Error; err != nil {
		return model.PagedSummary{}, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 15
	}
	offset := (page - 1) * pageSize

	var expensesDB []model.Expense
	if err := query.Session(&gorm.Session{}).
		Order("transaction_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&expensesDB).Error; err != nil {
		return model.PagedSummary{}, err
	}

	totalPages := 0
	if pageSize > 0 {
		totalPages = int((totalItems + int64(pageSize) - 1) / int64(pageSize))
	}

	expenses := make([]model.ExpenseResponse, 0, len(expensesDB))
	for _, e := range expensesDB {
		expenses = append(expenses, model.ExpenseResponse{
			ID:            e.ID,
			UserID:        e.UserID,
			Category:      e.Category,
			Amount:        e.Amount,
			Description:   e.Description,
			TransactionAt: e.TransactionAt,
			CreatedAt:     e.CreatedAt,
			UpdatedAt:     e.UpdatedAt,
		})
	}

	return model.PagedSummary{
		Amount:      summary.TotalAmount,
		Data:        expenses,
		CurrentPage: page,
		LastPage:    totalPages,
		TotalItems:  totalItems,
		PerPage:     pageSize,
	}, nil
}
