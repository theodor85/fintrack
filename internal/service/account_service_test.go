package service

import (
	"context"
	"errors"
	"fintrack/internal/entity"
	"fintrack/internal/view"
	"testing"
)

func setupTestService() *AccountService {
	return NewAccountService(newMockAccountRepo(), newMockCurrencyRepo())
}

func TestCreateAccount_RootAccount(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	tests := []struct {
		name         string
		accountType  string
		expectedCode string
	}{
		{"first asset", entity.AccountTypeAsset, "1010"},
		{"first liability", entity.AccountTypeLiability, "2010"},
		{"first equity", entity.AccountTypeEquity, "3010"},
		{"first income", entity.AccountTypeIncome, "4010"},
		{"first expense", entity.AccountTypeExpense, "5010"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := view.AccountCreateRequest{
				Name:        "Test Account",
				AccountType: tt.accountType,
				CurrencyID:  1,
				Description: "Test",
			}

			result, err := svc.createAccount(ctx, req)
			if err != nil {
				t.Fatalf("CreateAccount failed: %v", err)
			}

			if result.Code != tt.expectedCode {
				t.Errorf("Code = %q, want %q", result.Code, tt.expectedCode)
			}
		})
	}
}

func TestCreateAccount_SecondRootAccount(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	// Create first account
	req1 := view.AccountCreateRequest{
		Name:        "First",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
	}
	_, err := svc.createAccount(ctx, req1)
	if err != nil {
		t.Fatalf("Create first account failed: %v", err)
	}

	// Create second account
	req2 := view.AccountCreateRequest{
		Name:        "Second",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
	}
	result, err := svc.createAccount(ctx, req2)
	if err != nil {
		t.Fatalf("Create second account failed: %v", err)
	}

	if result.Code != "1020" {
		t.Errorf("Code = %q, want 1020", result.Code)
	}
}

func TestCreateAccount_SubAccount(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	// Create parent
	parentReq := view.AccountCreateRequest{
		Name:        "Parent",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
	}
	parent, err := svc.createAccount(ctx, parentReq)
	if err != nil {
		t.Fatalf("Create parent failed: %v", err)
	}

	// Create first sub-account
	req1 := view.AccountCreateRequest{
		Name:        "Sub 1",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		ParentID:    &parent.ID,
	}
	sub1, err := svc.createAccount(ctx, req1)
	if err != nil {
		t.Fatalf("Create sub 1 failed: %v", err)
	}

	if sub1.Code != "1011" {
		t.Errorf("Sub 1 code = %q, want 1011", sub1.Code)
	}

	// Create second sub-account
	req2 := view.AccountCreateRequest{
		Name:        "Sub 2",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		ParentID:    &parent.ID,
	}
	sub2, err := svc.createAccount(ctx, req2)
	if err != nil {
		t.Fatalf("Create sub 2 failed: %v", err)
	}

	if sub2.Code != "1012" {
		t.Errorf("Sub 2 code = %q, want 1012", sub2.Code)
	}
}

func TestCreateAccount_Validation(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	tests := []struct {
		name    string
		req     view.AccountCreateRequest
		wantErr string
	}{
		{
			name:    "empty name",
			req:     view.AccountCreateRequest{Name: "", AccountType: entity.AccountTypeAsset, CurrencyID: 1},
			wantErr: ErrValidation,
		},
		{
			name:    "invalid account type",
			req:     view.AccountCreateRequest{Name: "Test", AccountType: "invalid", CurrencyID: 1},
			wantErr: ErrValidation,
		},
		{
			name:    "invalid currency",
			req:     view.AccountCreateRequest{Name: "Test", AccountType: entity.AccountTypeAsset, CurrencyID: 999},
			wantErr: ErrValidation,
		},
		{
			name:    "non-existing parent",
			req:     view.AccountCreateRequest{Name: "Test", AccountType: entity.AccountTypeAsset, CurrencyID: 1, ParentID: func() *int64 { id := int64(999); return &id }()},
			wantErr: ErrValidation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.createAccount(ctx, tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			var appErr *AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("expected AppError, got %T", err)
			}

			if appErr.Code != tt.wantErr {
				t.Errorf("error code = %q, want %q", appErr.Code, tt.wantErr)
			}
		})
	}
}

func TestCreateAccount_ParentTypeMismatch(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	// Create parent asset
	parentReq := view.AccountCreateRequest{
		Name:        "Parent Asset",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
	}
	parent, err := svc.createAccount(ctx, parentReq)
	if err != nil {
		t.Fatalf("Create parent failed: %v", err)
	}

	// Try to create liability sub-account under asset parent
	req := view.AccountCreateRequest{
		Name:        "Sub Liability",
		AccountType: entity.AccountTypeLiability,
		CurrencyID:  1,
		ParentID:    &parent.ID,
	}

	_, err = svc.createAccount(ctx, req)
	if err == nil {
		t.Fatal("expected error for type mismatch")
	}

	var appErr *AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T", err)
	}

	if appErr.Code != ErrInvalidParent {
		t.Errorf("error code = %q, want %q", appErr.Code, ErrInvalidParent)
	}
}

func TestCreateAccount_CodeLimits(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	// Create 99 root accounts (should succeed)
	for i := 0; i < 99; i++ {
		req := view.AccountCreateRequest{
			Name:        "Account",
			AccountType: entity.AccountTypeAsset,
			CurrencyID:  1,
		}
		_, err := svc.createAccount(ctx, req)
		if err != nil {
			t.Fatalf("Create account %d failed: %v", i, err)
		}
	}

	// 100th should fail
	req := view.AccountCreateRequest{
		Name:        "Account 100",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
	}
	_, err := svc.createAccount(ctx, req)
	if err == nil {
		t.Fatal("expected error for exceeding root account limit")
	}

	var appErr *AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T", err)
	}

	if appErr.Code != ErrCodeLimitExceeded {
		t.Errorf("error code = %q, want %q", appErr.Code, ErrCodeLimitExceeded)
	}
}

func TestCreateAccount_SubAccountLimit(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	// Create parent
	parentReq := view.AccountCreateRequest{
		Name:        "Parent",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
	}
	parent, err := svc.createAccount(ctx, parentReq)
	if err != nil {
		t.Fatalf("Create parent failed: %v", err)
	}

	// Create 9 sub-accounts (should succeed)
	for i := 0; i < 9; i++ {
		req := view.AccountCreateRequest{
			Name:        "Sub",
			AccountType: entity.AccountTypeAsset,
			CurrencyID:  1,
			ParentID:    &parent.ID,
		}
		_, err := svc.createAccount(ctx, req)
		if err != nil {
			t.Fatalf("Create sub-account %d failed: %v", i, err)
		}
	}

	// 10th should fail
	req := view.AccountCreateRequest{
		Name:        "Sub 10",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		ParentID:    &parent.ID,
	}
	_, err = svc.createAccount(ctx, req)
	if err == nil {
		t.Fatal("expected error for exceeding sub-account limit")
	}

	var appErr *AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T", err)
	}

	if appErr.Code != ErrCodeLimitExceeded {
		t.Errorf("error code = %q, want %q", appErr.Code, ErrCodeLimitExceeded)
	}
}

func TestUpdateAccount(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	// Create account
	createReq := view.AccountCreateRequest{
		Name:        "Original",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		Description: "Original description",
	}
	created, err := svc.createAccount(ctx, createReq)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Update account
	updateReq := view.AccountUpdateRequest{
		ID:          created.ID,
		Name:        "Updated",
		CurrencyID:  2, // Change to EUR
		Description: "Updated description",
	}
	updated, err := svc.updateAccount(ctx, updateReq)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// Verify updates
	if updated.Name != "Updated" {
		t.Errorf("Name = %q, want Updated", updated.Name)
	}
	if updated.CurrencyID != 2 {
		t.Errorf("CurrencyID = %d, want 2", updated.CurrencyID)
	}
	if updated.CurrencyCode != "EUR" {
		t.Errorf("CurrencyCode = %q, want EUR", updated.CurrencyCode)
	}
	if updated.Description != "Updated description" {
		t.Errorf("Description = %q, want 'Updated description'", updated.Description)
	}

	// Verify code and type didn't change
	if updated.Code != created.Code {
		t.Error("Code should not change on update")
	}
	if updated.AccountType != created.AccountType {
		t.Error("AccountType should not change on update")
	}
}

func TestDeleteAccount_Success(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	// Create account without children
	req := view.AccountCreateRequest{
		Name:        "Test",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
	}
	created, err := svc.createAccount(ctx, req)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Delete should succeed
	err = svc.deleteAccount(ctx, created.ID)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify deleted
	_, err = svc.getAccount(ctx, created.ID)
	if err == nil {
		t.Error("expected error for deleted account")
	}
}

func TestDeleteAccount_HasChildren(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	// Create parent
	parentReq := view.AccountCreateRequest{
		Name:        "Parent",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
	}
	parent, err := svc.createAccount(ctx, parentReq)
	if err != nil {
		t.Fatalf("Create parent failed: %v", err)
	}

	// Create child
	childReq := view.AccountCreateRequest{
		Name:        "Child",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		ParentID:    &parent.ID,
	}
	_, err = svc.createAccount(ctx, childReq)
	if err != nil {
		t.Fatalf("Create child failed: %v", err)
	}

	// Delete parent should fail
	err = svc.deleteAccount(ctx, parent.ID)
	if err == nil {
		t.Fatal("expected error when deleting parent with children")
	}

	var appErr *AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T", err)
	}

	if appErr.Code != ErrHasChildren {
		t.Errorf("error code = %q, want %q", appErr.Code, ErrHasChildren)
	}
}

func TestGetAccountList(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	// Create accounts of different types
	accounts := []view.AccountCreateRequest{
		{Name: "Cash", AccountType: entity.AccountTypeAsset, CurrencyID: 1},
		{Name: "Bank", AccountType: entity.AccountTypeAsset, CurrencyID: 2},
		{Name: "Loan", AccountType: entity.AccountTypeLiability, CurrencyID: 1},
		{Name: "Sales", AccountType: entity.AccountTypeIncome, CurrencyID: 1},
	}

	for _, req := range accounts {
		_, err := svc.createAccount(ctx, req)
		if err != nil {
			t.Fatalf("Create account failed: %v", err)
		}
	}

	// Get grouped list
	groups, err := svc.getAccountList(ctx)
	if err != nil {
		t.Fatalf("GetAccountList failed: %v", err)
	}

	// Should have 3 groups (asset, liability, income)
	if len(groups) != 3 {
		t.Errorf("expected 3 groups, got %d", len(groups))
	}

	// Verify group order: asset, liability, income
	expectedOrder := []string{entity.AccountTypeAsset, entity.AccountTypeLiability, entity.AccountTypeIncome}
	for i, group := range groups {
		if group.AccountType != expectedOrder[i] {
			t.Errorf("group[%d].AccountType = %q, want %q", i, group.AccountType, expectedOrder[i])
		}
	}

	// Verify asset group has 2 accounts
	assetGroup := groups[0]
	if len(assetGroup.Accounts) != 2 {
		t.Errorf("asset group has %d accounts, want 2", len(assetGroup.Accounts))
	}

	// Verify currency codes are populated
	for _, acc := range assetGroup.Accounts {
		if acc.CurrencyCode == "" {
			t.Error("CurrencyCode should be populated")
		}
	}
}

func TestGetCurrencies(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	currencies, err := svc.getCurrencies(ctx)
	if err != nil {
		t.Fatalf("GetCurrencies failed: %v", err)
	}

	if len(currencies) != 4 {
		t.Errorf("expected 4 currencies, got %d", len(currencies))
	}

	// Verify first currency
	if currencies[0].Code != "USD" {
		t.Errorf("first currency code = %q, want USD", currencies[0].Code)
	}
	if currencies[0].Symbol != "$" {
		t.Errorf("first currency symbol = %q, want $", currencies[0].Symbol)
	}
}

func TestGenerateCode_SequentialRootAccounts(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	// Create 5 sequential asset accounts
	expectedCodes := []string{"1010", "1020", "1030", "1040", "1050"}

	for i, expectedCode := range expectedCodes {
		req := view.AccountCreateRequest{
			Name:        "Account",
			AccountType: entity.AccountTypeAsset,
			CurrencyID:  1,
		}
		result, err := svc.createAccount(ctx, req)
		if err != nil {
			t.Fatalf("Create account %d failed: %v", i, err)
		}

		if result.Code != expectedCode {
			t.Errorf("account[%d].Code = %q, want %q", i, result.Code, expectedCode)
		}
	}
}

func TestGenerateCode_SequentialSubAccounts(t *testing.T) {
	svc := setupTestService()
	ctx := context.Background()

	// Create parent
	parentReq := view.AccountCreateRequest{
		Name:        "Parent",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
	}
	parent, err := svc.createAccount(ctx, parentReq)
	if err != nil {
		t.Fatalf("Create parent failed: %v", err)
	}

	// Create 5 sequential sub-accounts
	expectedCodes := []string{"1011", "1012", "1013", "1014", "1015"}

	for i, expectedCode := range expectedCodes {
		req := view.AccountCreateRequest{
			Name:        "Sub",
			AccountType: entity.AccountTypeAsset,
			CurrencyID:  1,
			ParentID:    &parent.ID,
		}
		result, err := svc.createAccount(ctx, req)
		if err != nil {
			t.Fatalf("Create sub-account %d failed: %v", i, err)
		}

		if result.Code != expectedCode {
			t.Errorf("sub-account[%d].Code = %q, want %q", i, result.Code, expectedCode)
		}
	}
}
