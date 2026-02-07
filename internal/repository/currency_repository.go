package repository

import (
	"context"
	"fintrack/internal/entity"
)

// CurrencyRepository defines the interface for currency data access
type CurrencyRepository interface {
	GetAll(ctx context.Context) ([]entity.Currency, error)
	GetByID(ctx context.Context, id int64) (*entity.Currency, error)
}
