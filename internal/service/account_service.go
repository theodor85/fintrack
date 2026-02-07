package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"fintrack/internal/entity"
	"fintrack/internal/repository"
	"fintrack/internal/view"
)

// AccountService provides business logic for account management
type AccountService struct {
	accountRepo  repository.AccountRepository
	currencyRepo repository.CurrencyRepository
}

// NewAccountService creates a new account service
func NewAccountService(accountRepo repository.AccountRepository, currencyRepo repository.CurrencyRepository) *AccountService {
	return &AccountService{
		accountRepo:  accountRepo,
		currencyRepo: currencyRepo,
	}
}

// GetAccountList returns all accounts grouped by type (Wails export)
func (s *AccountService) GetAccountList() ([]view.AccountGroupView, error) {
	return s.getAccountList(context.Background())
}

func (s *AccountService) getAccountList(ctx context.Context) ([]view.AccountGroupView, error) {
	// Get all accounts
	accounts, err := s.accountRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	// Get all currencies for lookup
	currencies, err := s.currencyRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	// Create currency lookup map
	currencyMap := make(map[int64]entity.Currency)
	for _, c := range currencies {
		currencyMap[c.ID] = c
	}

	// Create account lookup map for parent names
	accountMap := make(map[int64]entity.Account)
	for _, a := range accounts {
		accountMap[a.ID] = a
	}

	// Group accounts by type
	groups := make(map[string][]view.AccountView)
	for _, acc := range accounts {
		accountView := view.AccountView{
			ID:          acc.ID,
			Code:        acc.Code,
			Name:        acc.Name,
			AccountType: acc.AccountType,
			CurrencyID:  acc.CurrencyID,
			ParentID:    acc.ParentID,
			Description: acc.Description,
			IsActive:    acc.IsActive,
		}

		// Add currency code
		if currency, ok := currencyMap[acc.CurrencyID]; ok {
			accountView.CurrencyCode = currency.Code
		}

		// Add parent name
		if acc.ParentID != nil {
			if parent, ok := accountMap[*acc.ParentID]; ok {
				accountView.ParentName = parent.Name
			}
		}

		groups[acc.AccountType] = append(groups[acc.AccountType], accountView)
	}

	// Create ordered group views
	accountTypes := []struct {
		Type string
		Name string
	}{
		{entity.AccountTypeAsset, "Активы"},
		{entity.AccountTypeLiability, "Обязательства"},
		{entity.AccountTypeEquity, "Капитал"},
		{entity.AccountTypeIncome, "Доходы"},
		{entity.AccountTypeExpense, "Расходы"},
	}

	var result []view.AccountGroupView
	for _, at := range accountTypes {
		if accounts, ok := groups[at.Type]; ok {
			result = append(result, view.AccountGroupView{
				AccountType:     at.Type,
				AccountTypeName: at.Name,
				Accounts:        accounts,
			})
		}
	}

	return result, nil
}

// GetAccount returns a single account by ID (Wails export)
func (s *AccountService) GetAccount(id int64) (*view.AccountView, error) {
	return s.getAccount(context.Background(), id)
}

func (s *AccountService) getAccount(ctx context.Context, id int64) (*view.AccountView, error) {
	account, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, NewNotFoundError("Account not found")
	}

	// Get currency
	currency, err := s.currencyRepo.GetByID(ctx, account.CurrencyID)
	if err != nil {
		return nil, err
	}

	accountView := &view.AccountView{
		ID:          account.ID,
		Code:        account.Code,
		Name:        account.Name,
		AccountType: account.AccountType,
		CurrencyID:  account.CurrencyID,
		ParentID:    account.ParentID,
		Description: account.Description,
		IsActive:    account.IsActive,
	}

	if currency != nil {
		accountView.CurrencyCode = currency.Code
	}

	// Get parent name if exists
	if account.ParentID != nil {
		parent, err := s.accountRepo.GetByID(ctx, *account.ParentID)
		if err == nil && parent != nil {
			accountView.ParentName = parent.Name
		}
	}

	return accountView, nil
}

// CreateAccount creates a new account with auto-generated code (Wails export)
func (s *AccountService) CreateAccount(req view.AccountCreateRequest) (*view.AccountView, error) {
	return s.createAccount(context.Background(), req)
}

func (s *AccountService) createAccount(ctx context.Context, req view.AccountCreateRequest) (*view.AccountView, error) {
	// Validate request
	if err := s.validateCreateRequest(ctx, req); err != nil {
		return nil, err
	}

	// Generate account code
	code, err := s.generateCode(ctx, req.AccountType, req.ParentID)
	if err != nil {
		return nil, err
	}

	// Create account entity
	account := &entity.Account{
		Code:        code,
		Name:        req.Name,
		AccountType: req.AccountType,
		CurrencyID:  req.CurrencyID,
		ParentID:    req.ParentID,
		Description: req.Description,
		IsActive:    true,
	}

	// Save to repository
	id, err := s.accountRepo.Create(ctx, account)
	if err != nil {
		return nil, err
	}

	// Return created account
	return s.getAccount(ctx, id)
}

// UpdateAccount updates an existing account (Wails export)
func (s *AccountService) UpdateAccount(req view.AccountUpdateRequest) (*view.AccountView, error) {
	return s.updateAccount(context.Background(), req)
}

func (s *AccountService) updateAccount(ctx context.Context, req view.AccountUpdateRequest) (*view.AccountView, error) {
	// Validate
	if strings.TrimSpace(req.Name) == "" {
		return nil, NewValidationError("Account name is required")
	}

	// Check if account exists
	account, err := s.accountRepo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, NewNotFoundError("Account not found")
	}

	// Check if currency exists
	currency, err := s.currencyRepo.GetByID(ctx, req.CurrencyID)
	if err != nil {
		return nil, err
	}
	if currency == nil {
		return nil, NewValidationError("Invalid currency ID")
	}

	// Update allowed fields only
	account.Name = req.Name
	account.CurrencyID = req.CurrencyID
	account.Description = req.Description

	// Save updates
	if err := s.accountRepo.Update(ctx, account); err != nil {
		return nil, err
	}

	// Return updated account
	return s.getAccount(ctx, req.ID)
}

// DeleteAccount deletes an account (only if it has no children) (Wails export)
func (s *AccountService) DeleteAccount(id int64) error {
	return s.deleteAccount(context.Background(), id)
}

func (s *AccountService) deleteAccount(ctx context.Context, id int64) error {
	// Check if account exists
	account, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if account == nil {
		return NewNotFoundError("Account not found")
	}

	// Check if account has children
	hasChildren, err := s.accountRepo.HasChildren(ctx, id)
	if err != nil {
		return err
	}
	if hasChildren {
		return NewHasChildrenError("Cannot delete account with sub-accounts")
	}

	// Delete account
	return s.accountRepo.Delete(ctx, id)
}

// GetCurrencies returns all available currencies (Wails export)
func (s *AccountService) GetCurrencies() ([]view.CurrencyView, error) {
	return s.getCurrencies(context.Background())
}

func (s *AccountService) getCurrencies(ctx context.Context) ([]view.CurrencyView, error) {
	currencies, err := s.currencyRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]view.CurrencyView, len(currencies))
	for i, c := range currencies {
		result[i] = view.CurrencyView{
			ID:     c.ID,
			Code:   c.Code,
			Name:   c.Name,
			Symbol: c.Symbol,
		}
	}

	return result, nil
}

// validateCreateRequest validates the create account request
func (s *AccountService) validateCreateRequest(ctx context.Context, req view.AccountCreateRequest) error {
	// Check name
	if strings.TrimSpace(req.Name) == "" {
		return NewValidationError("Account name is required")
	}

	// Check account type
	if !entity.IsValidAccountType(req.AccountType) {
		return NewValidationError("Invalid account type")
	}

	// Check currency exists
	currency, err := s.currencyRepo.GetByID(ctx, req.CurrencyID)
	if err != nil {
		return err
	}
	if currency == nil {
		return NewValidationError("Invalid currency ID")
	}

	// If parent is specified, validate it
	if req.ParentID != nil {
		parent, err := s.accountRepo.GetByID(ctx, *req.ParentID)
		if err != nil {
			return err
		}
		if parent == nil {
			return NewValidationError("Parent account not found")
		}

		// Parent must be same type
		if parent.AccountType != req.AccountType {
			return NewInvalidParentError("Parent account must be of the same type")
		}
	}

	return nil
}

// generateCode generates a new account code based on type and parent
func (s *AccountService) generateCode(ctx context.Context, accountType string, parentID *int64) (string, error) {
	if parentID == nil {
		// Root account - format: X010, X020, etc.
		return s.generateRootCode(ctx, accountType)
	}

	// Sub-account - format: XYZ1, XYZ2, etc.
	return s.generateSubCode(ctx, *parentID)
}

// generateRootCode generates a code for a root account
func (s *AccountService) generateRootCode(ctx context.Context, accountType string) (string, error) {
	prefix := entity.GetAccountTypePrefix(accountType)
	if prefix == "" {
		return "", NewValidationError("Invalid account type")
	}

	// Get max existing code for this type
	maxCode, err := s.accountRepo.GetMaxCodeByType(ctx, accountType)
	if err != nil {
		return "", err
	}

	if maxCode == nil {
		// First account of this type
		return prefix + "010", nil
	}

	// Parse YZ from existing code (digits 2-3)
	if len(*maxCode) < 4 {
		return "", fmt.Errorf("invalid existing code format: %s", *maxCode)
	}

	yzStr := (*maxCode)[1:3]
	yz, err := strconv.Atoi(yzStr)
	if err != nil {
		return "", fmt.Errorf("invalid code format: %s", *maxCode)
	}

	// Increment
	yz++
	if yz > 99 {
		return "", NewCodeLimitExceededError("Maximum number of root accounts (99) reached for this type")
	}

	// Format: X + YZ + 0
	return fmt.Sprintf("%s%02d0", prefix, yz), nil
}

// generateSubCode generates a code for a sub-account
func (s *AccountService) generateSubCode(ctx context.Context, parentID int64) (string, error) {
	// Get parent account
	parent, err := s.accountRepo.GetByID(ctx, parentID)
	if err != nil {
		return "", err
	}
	if parent == nil {
		return "", NewValidationError("Parent account not found")
	}

	// Get XYZ from parent code (first 3 digits)
	if len(parent.Code) < 3 {
		return "", fmt.Errorf("invalid parent code format: %s", parent.Code)
	}
	xyz := parent.Code[:3]

	// Get max existing sub-code
	maxCode, err := s.accountRepo.GetMaxSubCode(ctx, parentID)
	if err != nil {
		return "", err
	}

	if maxCode == nil {
		// First sub-account
		return xyz + "1", nil
	}

	// Parse N from existing code (last digit)
	if len(*maxCode) < 4 {
		return "", fmt.Errorf("invalid existing sub-code format: %s", *maxCode)
	}

	nStr := (*maxCode)[3:4]
	n, err := strconv.Atoi(nStr)
	if err != nil {
		return "", fmt.Errorf("invalid sub-code format: %s", *maxCode)
	}

	// Increment
	n++
	if n > 9 {
		return "", NewCodeLimitExceededError("Maximum number of sub-accounts (9) reached for this parent")
	}

	return fmt.Sprintf("%s%d", xyz, n), nil
}
