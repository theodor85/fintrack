package entity

import "time"

// Account represents a chart of accounts entry
type Account struct {
	ID          int64     `db:"id"`
	Code        string    `db:"code"`
	Name        string    `db:"name"`
	AccountType string    `db:"account_type"`
	CurrencyID  int64     `db:"currency_id"`
	ParentID    *int64    `db:"parent_id"` // nil for root accounts
	Description string    `db:"description"`
	IsActive    bool      `db:"is_active"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

// Account type constants
const (
	AccountTypeAsset     = "asset"      // Code: 1XXX
	AccountTypeLiability = "liability"  // Code: 2XXX
	AccountTypeEquity    = "equity"     // Code: 3XXX
	AccountTypeIncome    = "income"     // Code: 4XXX
	AccountTypeExpense   = "expense"    // Code: 5XXX
)

// ValidAccountTypes returns a slice of all valid account types
func ValidAccountTypes() []string {
	return []string{
		AccountTypeAsset,
		AccountTypeLiability,
		AccountTypeEquity,
		AccountTypeIncome,
		AccountTypeExpense,
	}
}

// IsValidAccountType checks if the given account type is valid
func IsValidAccountType(accountType string) bool {
	for _, t := range ValidAccountTypes() {
		if t == accountType {
			return true
		}
	}
	return false
}

// GetAccountTypePrefix returns the first digit of the code for the given account type
func GetAccountTypePrefix(accountType string) string {
	switch accountType {
	case AccountTypeAsset:
		return "1"
	case AccountTypeLiability:
		return "2"
	case AccountTypeEquity:
		return "3"
	case AccountTypeIncome:
		return "4"
	case AccountTypeExpense:
		return "5"
	default:
		return ""
	}
}
