package sqlite

import (
	"context"
	"fintrack/internal/entity"
	"testing"
	"time"
)

func TestAccountRepo_Create(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	account := &entity.Account{
		Code:        "1010",
		Name:        "Cash",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1, // USD from seed data
		ParentID:    nil,
		Description: "Cash account",
		IsActive:    true,
	}

	id, err := repo.Create(ctx, account)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if id == 0 {
		t.Error("expected non-zero ID")
	}

	// Verify the account was created
	created, err := repo.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}

	if created == nil {
		t.Fatal("expected account to be found")
	}

	if created.Code != account.Code {
		t.Errorf("Code = %q, want %q", created.Code, account.Code)
	}
	if created.Name != account.Name {
		t.Errorf("Name = %q, want %q", created.Name, account.Name)
	}
}

func TestAccountRepo_GetByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	// Create an account
	account := &entity.Account{
		Code:        "1010",
		Name:        "Cash",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		Description: "Cash account",
		IsActive:    true,
	}

	id, err := repo.Create(ctx, account)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	tests := []struct {
		name    string
		id      int64
		wantNil bool
	}{
		{"existing account", id, false},
		{"non-existing account", 9999, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetByID(ctx, tt.id)
			if err != nil {
				t.Fatalf("GetByID failed: %v", err)
			}

			if tt.wantNil && got != nil {
				t.Error("expected nil, got account")
			}
			if !tt.wantNil && got == nil {
				t.Error("expected account, got nil")
			}
		})
	}
}

func TestAccountRepo_GetByCode(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	// Create an account
	account := &entity.Account{
		Code:        "1010",
		Name:        "Cash",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		Description: "Cash account",
		IsActive:    true,
	}

	_, err := repo.Create(ctx, account)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	tests := []struct {
		name    string
		code    string
		wantNil bool
	}{
		{"existing code", "1010", false},
		{"non-existing code", "9999", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetByCode(ctx, tt.code)
			if err != nil {
				t.Fatalf("GetByCode failed: %v", err)
			}

			if tt.wantNil && got != nil {
				t.Error("expected nil, got account")
			}
			if !tt.wantNil && got == nil {
				t.Error("expected account, got nil")
			}
		})
	}
}

func TestAccountRepo_GetAll(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	// Initially empty
	accounts, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll failed: %v", err)
	}
	if len(accounts) != 0 {
		t.Errorf("expected 0 accounts, got %d", len(accounts))
	}

	// Create accounts
	for i := 0; i < 3; i++ {
		account := &entity.Account{
			Code:        "101" + string(rune('0'+i)),
			Name:        "Account " + string(rune('1'+i)),
			AccountType: entity.AccountTypeAsset,
			CurrencyID:  1,
			IsActive:    true,
		}
		_, err := repo.Create(ctx, account)
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
	}

	// Get all
	accounts, err = repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll failed: %v", err)
	}
	if len(accounts) != 3 {
		t.Errorf("expected 3 accounts, got %d", len(accounts))
	}

	// Check ordering by code
	if len(accounts) >= 2 && accounts[0].Code > accounts[1].Code {
		t.Error("expected accounts to be ordered by code")
	}
}

func TestAccountRepo_GetByType(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	// Create accounts of different types
	accounts := []*entity.Account{
		{Code: "1010", Name: "Cash", AccountType: entity.AccountTypeAsset, CurrencyID: 1, IsActive: true},
		{Code: "1020", Name: "Bank", AccountType: entity.AccountTypeAsset, CurrencyID: 1, IsActive: true},
		{Code: "2010", Name: "Loan", AccountType: entity.AccountTypeLiability, CurrencyID: 1, IsActive: true},
	}

	for _, acc := range accounts {
		_, err := repo.Create(ctx, acc)
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
	}

	// Get by type
	assets, err := repo.GetByType(ctx, entity.AccountTypeAsset)
	if err != nil {
		t.Fatalf("GetByType failed: %v", err)
	}
	if len(assets) != 2 {
		t.Errorf("expected 2 assets, got %d", len(assets))
	}

	liabilities, err := repo.GetByType(ctx, entity.AccountTypeLiability)
	if err != nil {
		t.Fatalf("GetByType failed: %v", err)
	}
	if len(liabilities) != 1 {
		t.Errorf("expected 1 liability, got %d", len(liabilities))
	}
}

func TestAccountRepo_GetChildren(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	// Create parent account
	parent := &entity.Account{
		Code:        "1010",
		Name:        "Cash",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		IsActive:    true,
	}
	parentID, err := repo.Create(ctx, parent)
	if err != nil {
		t.Fatalf("Create parent failed: %v", err)
	}

	// Create child accounts
	for i := 0; i < 2; i++ {
		child := &entity.Account{
			Code:        "101" + string(rune('1'+i)),
			Name:        "Sub " + string(rune('1'+i)),
			AccountType: entity.AccountTypeAsset,
			CurrencyID:  1,
			ParentID:    &parentID,
			IsActive:    true,
		}
		_, err := repo.Create(ctx, child)
		if err != nil {
			t.Fatalf("Create child failed: %v", err)
		}
	}

	// Get children
	children, err := repo.GetChildren(ctx, parentID)
	if err != nil {
		t.Fatalf("GetChildren failed: %v", err)
	}
	if len(children) != 2 {
		t.Errorf("expected 2 children, got %d", len(children))
	}
}

func TestAccountRepo_Update(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	// Create account
	account := &entity.Account{
		Code:        "1010",
		Name:        "Cash",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		Description: "Original",
		IsActive:    true,
	}
	id, err := repo.Create(ctx, account)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Update account
	account.ID = id
	account.Name = "Updated Cash"
	account.Description = "Updated description"
	account.CurrencyID = 2 // EUR

	time.Sleep(10 * time.Millisecond) // Ensure updated_at is different

	err = repo.Update(ctx, account)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// Verify update
	updated, err := repo.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}

	if updated.Name != "Updated Cash" {
		t.Errorf("Name = %q, want %q", updated.Name, "Updated Cash")
	}
	if updated.Description != "Updated description" {
		t.Errorf("Description = %q, want %q", updated.Description, "Updated description")
	}
	if updated.CurrencyID != 2 {
		t.Errorf("CurrencyID = %d, want %d", updated.CurrencyID, 2)
	}
	if updated.Code != "1010" {
		t.Error("Code should not change on update")
	}
}

func TestAccountRepo_Delete(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	// Create account
	account := &entity.Account{
		Code:        "1010",
		Name:        "Cash",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		IsActive:    true,
	}
	id, err := repo.Create(ctx, account)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Delete
	err = repo.Delete(ctx, id)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify deleted
	deleted, err := repo.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if deleted != nil {
		t.Error("expected account to be deleted")
	}
}

func TestAccountRepo_Deactivate(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	// Create account
	account := &entity.Account{
		Code:        "1010",
		Name:        "Cash",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		IsActive:    true,
	}
	id, err := repo.Create(ctx, account)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Deactivate
	err = repo.Deactivate(ctx, id)
	if err != nil {
		t.Fatalf("Deactivate failed: %v", err)
	}

	// Verify deactivated
	deactivated, err := repo.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if deactivated.IsActive {
		t.Error("expected account to be deactivated")
	}
}

func TestAccountRepo_GetMaxCodeByType(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	// No accounts yet
	maxCode, err := repo.GetMaxCodeByType(ctx, entity.AccountTypeAsset)
	if err != nil {
		t.Fatalf("GetMaxCodeByType failed: %v", err)
	}
	if maxCode != nil {
		t.Errorf("expected nil, got %q", *maxCode)
	}

	// Create accounts
	accounts := []*entity.Account{
		{Code: "1010", Name: "A1", AccountType: entity.AccountTypeAsset, CurrencyID: 1, IsActive: true},
		{Code: "1020", Name: "A2", AccountType: entity.AccountTypeAsset, CurrencyID: 1, IsActive: true},
	}

	for _, acc := range accounts {
		_, err := repo.Create(ctx, acc)
		if err != nil {
			t.Fatalf("Create failed: %v", err)
		}
	}

	// Get max code
	maxCode, err = repo.GetMaxCodeByType(ctx, entity.AccountTypeAsset)
	if err != nil {
		t.Fatalf("GetMaxCodeByType failed: %v", err)
	}
	if maxCode == nil {
		t.Fatal("expected max code")
	}
	if *maxCode != "1020" {
		t.Errorf("maxCode = %q, want %q", *maxCode, "1020")
	}
}

func TestAccountRepo_GetMaxSubCode(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	// Create parent
	parent := &entity.Account{
		Code:        "1010",
		Name:        "Cash",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		IsActive:    true,
	}
	parentID, err := repo.Create(ctx, parent)
	if err != nil {
		t.Fatalf("Create parent failed: %v", err)
	}

	// No sub-accounts yet
	maxCode, err := repo.GetMaxSubCode(ctx, parentID)
	if err != nil {
		t.Fatalf("GetMaxSubCode failed: %v", err)
	}
	if maxCode != nil {
		t.Errorf("expected nil, got %q", *maxCode)
	}

	// Create sub-accounts
	for i := 1; i <= 3; i++ {
		child := &entity.Account{
			Code:        "101" + string(rune('0'+i)),
			Name:        "Sub",
			AccountType: entity.AccountTypeAsset,
			CurrencyID:  1,
			ParentID:    &parentID,
			IsActive:    true,
		}
		_, err := repo.Create(ctx, child)
		if err != nil {
			t.Fatalf("Create child failed: %v", err)
		}
	}

	// Get max sub code
	maxCode, err = repo.GetMaxSubCode(ctx, parentID)
	if err != nil {
		t.Fatalf("GetMaxSubCode failed: %v", err)
	}
	if maxCode == nil {
		t.Fatal("expected max code")
	}
	if *maxCode != "1013" {
		t.Errorf("maxCode = %q, want %q", *maxCode, "1013")
	}
}

func TestAccountRepo_HasChildren(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewAccountRepository(db)
	ctx := context.Background()

	// Create parent
	parent := &entity.Account{
		Code:        "1010",
		Name:        "Cash",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		IsActive:    true,
	}
	parentID, err := repo.Create(ctx, parent)
	if err != nil {
		t.Fatalf("Create parent failed: %v", err)
	}

	// No children yet
	hasChildren, err := repo.HasChildren(ctx, parentID)
	if err != nil {
		t.Fatalf("HasChildren failed: %v", err)
	}
	if hasChildren {
		t.Error("expected no children")
	}

	// Create child
	child := &entity.Account{
		Code:        "1011",
		Name:        "Sub",
		AccountType: entity.AccountTypeAsset,
		CurrencyID:  1,
		ParentID:    &parentID,
		IsActive:    true,
	}
	_, err = repo.Create(ctx, child)
	if err != nil {
		t.Fatalf("Create child failed: %v", err)
	}

	// Has children now
	hasChildren, err = repo.HasChildren(ctx, parentID)
	if err != nil {
		t.Fatalf("HasChildren failed: %v", err)
	}
	if !hasChildren {
		t.Error("expected to have children")
	}
}
