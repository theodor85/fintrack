package sqlite

import (
	"context"
	"testing"
)

func TestCurrencyRepo_GetAll(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewCurrencyRepository(db)
	ctx := context.Background()

	currencies, err := repo.GetAll(ctx)
	if err != nil {
		t.Fatalf("GetAll failed: %v", err)
	}

	// Should have 4 seed currencies
	if len(currencies) != 4 {
		t.Errorf("expected 4 currencies, got %d", len(currencies))
	}

	// Check that currencies are ordered by code
	expectedCodes := []string{"EUR", "RSD", "RUB", "USD"}
	for i, currency := range currencies {
		if currency.Code != expectedCodes[i] {
			t.Errorf("currency[%d].Code = %q, want %q", i, currency.Code, expectedCodes[i])
		}
	}

	// Check first currency fields
	if currencies[0].Code != "EUR" {
		t.Errorf("first currency code = %q, want EUR", currencies[0].Code)
	}
	if currencies[0].Symbol != "€" {
		t.Errorf("first currency symbol = %q, want €", currencies[0].Symbol)
	}
	if currencies[0].DecimalPlaces != 2 {
		t.Errorf("first currency decimal_places = %d, want 2", currencies[0].DecimalPlaces)
	}
}

func TestCurrencyRepo_GetByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewCurrencyRepository(db)
	ctx := context.Background()

	tests := []struct {
		name     string
		id       int64
		wantNil  bool
		wantCode string
	}{
		{"USD exists", 1, false, "USD"},
		{"EUR exists", 2, false, "EUR"},
		{"non-existing", 999, true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			currency, err := repo.GetByID(ctx, tt.id)
			if err != nil {
				t.Fatalf("GetByID failed: %v", err)
			}

			if tt.wantNil && currency != nil {
				t.Error("expected nil, got currency")
			}
			if !tt.wantNil && currency == nil {
				t.Error("expected currency, got nil")
			}
			if !tt.wantNil && currency != nil && currency.Code != tt.wantCode {
				t.Errorf("Code = %q, want %q", currency.Code, tt.wantCode)
			}
		})
	}
}
