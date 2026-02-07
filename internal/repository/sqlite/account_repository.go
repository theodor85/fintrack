package sqlite

import (
	"context"
	"database/sql"
	"time"

	"fintrack/internal/entity"
	"fintrack/internal/repository"

	"github.com/jmoiron/sqlx"
)

type accountRepository struct {
	db *sqlx.DB
}

// NewAccountRepository creates a new SQLite account repository
func NewAccountRepository(db *sqlx.DB) repository.AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) Create(ctx context.Context, account *entity.Account) (int64, error) {
	query := `
		INSERT INTO accounts (code, name, account_type, currency_id, parent_id, description, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query,
		account.Code,
		account.Name,
		account.AccountType,
		account.CurrencyID,
		account.ParentID,
		account.Description,
		account.IsActive,
		now,
		now,
	)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func (r *accountRepository) GetByID(ctx context.Context, id int64) (*entity.Account, error) {
	var account entity.Account
	query := `SELECT * FROM accounts WHERE id = ?`

	err := r.db.GetContext(ctx, &account, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &account, nil
}

func (r *accountRepository) GetByCode(ctx context.Context, code string) (*entity.Account, error) {
	var account entity.Account
	query := `SELECT * FROM accounts WHERE code = ?`

	err := r.db.GetContext(ctx, &account, query, code)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &account, nil
}

func (r *accountRepository) GetAll(ctx context.Context) ([]entity.Account, error) {
	var accounts []entity.Account
	query := `SELECT * FROM accounts ORDER BY code`

	err := r.db.SelectContext(ctx, &accounts, query)
	if err != nil {
		return nil, err
	}

	return accounts, nil
}

func (r *accountRepository) GetByType(ctx context.Context, accountType string) ([]entity.Account, error) {
	var accounts []entity.Account
	query := `SELECT * FROM accounts WHERE account_type = ? ORDER BY code`

	err := r.db.SelectContext(ctx, &accounts, query, accountType)
	if err != nil {
		return nil, err
	}

	return accounts, nil
}

func (r *accountRepository) GetChildren(ctx context.Context, parentID int64) ([]entity.Account, error) {
	var accounts []entity.Account
	query := `SELECT * FROM accounts WHERE parent_id = ? ORDER BY code`

	err := r.db.SelectContext(ctx, &accounts, query, parentID)
	if err != nil {
		return nil, err
	}

	return accounts, nil
}

func (r *accountRepository) Update(ctx context.Context, account *entity.Account) error {
	query := `
		UPDATE accounts
		SET name = ?, currency_id = ?, description = ?, is_active = ?, updated_at = ?
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query,
		account.Name,
		account.CurrencyID,
		account.Description,
		account.IsActive,
		time.Now(),
		account.ID,
	)

	return err
}

func (r *accountRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM accounts WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *accountRepository) Deactivate(ctx context.Context, id int64) error {
	query := `UPDATE accounts SET is_active = 0, updated_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, time.Now(), id)
	return err
}

func (r *accountRepository) GetMaxCodeByType(ctx context.Context, accountType string) (*string, error) {
	var code sql.NullString
	query := `
		SELECT code FROM accounts
		WHERE account_type = ? AND parent_id IS NULL
		ORDER BY code DESC LIMIT 1
	`

	err := r.db.GetContext(ctx, &code, query, accountType)
	if err == sql.ErrNoRows || !code.Valid {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	result := code.String
	return &result, nil
}

func (r *accountRepository) GetMaxSubCode(ctx context.Context, parentID int64) (*string, error) {
	var code sql.NullString
	query := `
		SELECT code FROM accounts
		WHERE parent_id = ?
		ORDER BY code DESC LIMIT 1
	`

	err := r.db.GetContext(ctx, &code, query, parentID)
	if err == sql.ErrNoRows || !code.Valid {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	result := code.String
	return &result, nil
}

func (r *accountRepository) HasChildren(ctx context.Context, id int64) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM accounts WHERE parent_id = ?`

	err := r.db.GetContext(ctx, &count, query, id)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
