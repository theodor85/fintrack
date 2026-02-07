package view

// AccountView represents an account for API responses
type AccountView struct {
	ID           int64  `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	AccountType  string `json:"accountType"`
	CurrencyCode string `json:"currencyCode"`
	CurrencyID   int64  `json:"currencyId"`
	ParentID     *int64 `json:"parentId"`
	ParentName   string `json:"parentName,omitempty"`
	Description  string `json:"description"`
	IsActive     bool   `json:"isActive"`
}

// AccountGroupView represents a group of accounts by type
type AccountGroupView struct {
	AccountType     string        `json:"accountType"`
	AccountTypeName string        `json:"accountTypeName"`
	Accounts        []AccountView `json:"accounts"`
}

// AccountCreateRequest represents a request to create a new account
type AccountCreateRequest struct {
	Name        string `json:"name"`
	AccountType string `json:"accountType"`
	CurrencyID  int64  `json:"currencyId"`
	ParentID    *int64 `json:"parentId"`
	Description string `json:"description"`
}

// AccountUpdateRequest represents a request to update an existing account
type AccountUpdateRequest struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	CurrencyID  int64  `json:"currencyId"`
	Description string `json:"description"`
}
