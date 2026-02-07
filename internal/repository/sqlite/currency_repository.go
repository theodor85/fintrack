package sqlite

import (
	"context"
	"database/sql"

	"fintrack/internal/entity"
	"fintrack/internal/repository"

	"github.com/jmoiron/sqlx"
)

type currencyRepository struct {
	db *sqlx.DB
}

// NewCurrencyRepository creates a new SQLite currency repository
func NewCurrencyRepository(db *sqlx.DB) repository.CurrencyRepository {
	return &currencyRepository{db: db}
}

func (r *currencyRepository) GetAll(ctx context.Context) ([]entity.Currency, error) {
	var currencies []entity.Currency
	query := `SELECT * FROM currencies ORDER BY code`

	err := r.db.SelectContext(ctx, &currencies, query)
	if err != nil {
		return nil, err
	}

	return currencies, nil
}

func (r *currencyRepository) GetByID(ctx context.Context, id int64) (*entity.Currency, error) {
	var currency entity.Currency
	query := `SELECT * FROM currencies WHERE id = ?`

	err := r.db.GetContext(ctx, &currency, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &currency, nil
}
