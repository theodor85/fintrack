package repository

import (
	"context"
	"fintrack/internal/entity"
)

// AccountRepository defines the interface for account data access
type AccountRepository interface {
	// CRUD operations
	Create(ctx context.Context, account *entity.Account) (int64, error)
	GetByID(ctx context.Context, id int64) (*entity.Account, error)
	GetByCode(ctx context.Context, code string) (*entity.Account, error)
	GetAll(ctx context.Context) ([]entity.Account, error)
	GetByType(ctx context.Context, accountType string) ([]entity.Account, error)
	GetChildren(ctx context.Context, parentID int64) ([]entity.Account, error)
	Update(ctx context.Context, account *entity.Account) error
	Delete(ctx context.Context, id int64) error
	Deactivate(ctx context.Context, id int64) error

	// Helper methods for code generation
	GetMaxCodeByType(ctx context.Context, accountType string) (*string, error)
	GetMaxSubCode(ctx context.Context, parentID int64) (*string, error)
	HasChildren(ctx context.Context, id int64) (bool, error)
}
