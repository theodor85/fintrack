package service

import (
	"context"
	"fintrack/internal/entity"
	"sync"
	"time"
)

// mockAccountRepo is an in-memory implementation for testing
type mockAccountRepo struct {
	mu       sync.RWMutex
	accounts map[int64]entity.Account
	nextID   int64
}

func newMockAccountRepo() *mockAccountRepo {
	return &mockAccountRepo{
		accounts: make(map[int64]entity.Account),
		nextID:   1,
	}
}

func (m *mockAccountRepo) Create(ctx context.Context, account *entity.Account) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := m.nextID
	m.nextID++

	acc := *account
	acc.ID = id
	acc.CreatedAt = time.Now()
	acc.UpdatedAt = time.Now()
	m.accounts[id] = acc

	return id, nil
}

func (m *mockAccountRepo) GetByID(ctx context.Context, id int64) (*entity.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if acc, ok := m.accounts[id]; ok {
		result := acc
		return &result, nil
	}
	return nil, nil
}

func (m *mockAccountRepo) GetByCode(ctx context.Context, code string) (*entity.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, acc := range m.accounts {
		if acc.Code == code {
			result := acc
			return &result, nil
		}
	}
	return nil, nil
}

func (m *mockAccountRepo) GetAll(ctx context.Context) ([]entity.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []entity.Account
	for _, acc := range m.accounts {
		result = append(result, acc)
	}
	return result, nil
}

func (m *mockAccountRepo) GetByType(ctx context.Context, accountType string) ([]entity.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []entity.Account
	for _, acc := range m.accounts {
		if acc.AccountType == accountType {
			result = append(result, acc)
		}
	}
	return result, nil
}

func (m *mockAccountRepo) GetChildren(ctx context.Context, parentID int64) ([]entity.Account, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []entity.Account
	for _, acc := range m.accounts {
		if acc.ParentID != nil && *acc.ParentID == parentID {
			result = append(result, acc)
		}
	}
	return result, nil
}

func (m *mockAccountRepo) Update(ctx context.Context, account *entity.Account) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.accounts[account.ID]; !ok {
		return nil
	}

	acc := *account
	acc.UpdatedAt = time.Now()
	m.accounts[account.ID] = acc
	return nil
}

func (m *mockAccountRepo) Delete(ctx context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.accounts, id)
	return nil
}

func (m *mockAccountRepo) Deactivate(ctx context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if acc, ok := m.accounts[id]; ok {
		acc.IsActive = false
		acc.UpdatedAt = time.Now()
		m.accounts[id] = acc
	}
	return nil
}

func (m *mockAccountRepo) GetMaxCodeByType(ctx context.Context, accountType string) (*string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var maxCode string
	for _, acc := range m.accounts {
		if acc.AccountType == accountType && acc.ParentID == nil {
			if maxCode == "" || acc.Code > maxCode {
				maxCode = acc.Code
			}
		}
	}

	if maxCode == "" {
		return nil, nil
	}
	return &maxCode, nil
}

func (m *mockAccountRepo) GetMaxSubCode(ctx context.Context, parentID int64) (*string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var maxCode string
	for _, acc := range m.accounts {
		if acc.ParentID != nil && *acc.ParentID == parentID {
			if maxCode == "" || acc.Code > maxCode {
				maxCode = acc.Code
			}
		}
	}

	if maxCode == "" {
		return nil, nil
	}
	return &maxCode, nil
}

func (m *mockAccountRepo) HasChildren(ctx context.Context, id int64) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, acc := range m.accounts {
		if acc.ParentID != nil && *acc.ParentID == id {
			return true, nil
		}
	}
	return false, nil
}

// mockCurrencyRepo is an in-memory implementation for testing
type mockCurrencyRepo struct {
	currencies []entity.Currency
}

func newMockCurrencyRepo() *mockCurrencyRepo {
	return &mockCurrencyRepo{
		currencies: []entity.Currency{
			{ID: 1, Code: "USD", Name: "US Dollar", Symbol: "$", DecimalPlaces: 2},
			{ID: 2, Code: "EUR", Name: "Euro", Symbol: "€", DecimalPlaces: 2},
			{ID: 3, Code: "RUB", Name: "Russian Ruble", Symbol: "₽", DecimalPlaces: 2},
			{ID: 4, Code: "RSD", Name: "Serbian Dinar", Symbol: "RSD", DecimalPlaces: 2},
		},
	}
}

func (m *mockCurrencyRepo) GetAll(ctx context.Context) ([]entity.Currency, error) {
	return m.currencies, nil
}

func (m *mockCurrencyRepo) GetByID(ctx context.Context, id int64) (*entity.Currency, error) {
	for _, c := range m.currencies {
		if c.ID == id {
			result := c
			return &result, nil
		}
	}
	return nil, nil
}
