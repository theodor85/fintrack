package database

import (
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) *sqlx.DB {
	db, err := sqlx.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("failed to enable foreign keys: %v", err)
	}

	return db
}

func TestMigrate_AppliesMigrations(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Apply migrations
	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	// Check that migrations table exists and has records
	var count int
	err := db.Get(&count, "SELECT COUNT(*) FROM migrations")
	if err != nil {
		t.Fatalf("migrations table not created: %v", err)
	}

	if count == 0 {
		t.Error("expected at least one migration to be applied")
	}

	// Check that currencies table exists and has seed data
	err = db.Get(&count, "SELECT COUNT(*) FROM currencies")
	if err != nil {
		t.Fatalf("currencies table not created: %v", err)
	}

	if count != 4 {
		t.Errorf("expected 4 currencies, got %d", count)
	}

	// Check that accounts table exists
	err = db.Get(&count, "SELECT COUNT(*) FROM accounts")
	if err != nil {
		t.Fatalf("accounts table not created: %v", err)
	}

	if count != 0 {
		t.Errorf("expected 0 accounts initially, got %d", count)
	}
}

func TestMigrate_Idempotent(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Apply migrations twice
	if err := Migrate(db); err != nil {
		t.Fatalf("first Migrate failed: %v", err)
	}

	if err := Migrate(db); err != nil {
		t.Fatalf("second Migrate failed: %v", err)
	}

	// Check that migration was not applied twice
	var count int
	err := db.Get(&count, "SELECT COUNT(*) FROM migrations")
	if err != nil {
		t.Fatalf("failed to query migrations: %v", err)
	}

	if count != 1 {
		t.Errorf("expected 1 migration record, got %d", count)
	}

	// Check that currencies were not duplicated
	err = db.Get(&count, "SELECT COUNT(*) FROM currencies")
	if err != nil {
		t.Fatalf("failed to query currencies: %v", err)
	}

	if count != 4 {
		t.Errorf("expected 4 currencies after idempotent migration, got %d", count)
	}
}

func TestRollback_ReversesMigration(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Apply migrations
	if err := Migrate(db); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	// Rollback
	if err := Rollback(db, 1); err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	// Check that migrations table still exists (it's dropped in rollback)
	// but the migration record should be gone
	var count int
	err := db.Get(&count, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='migrations'")
	if err != nil {
		t.Fatalf("failed to check for migrations table: %v", err)
	}

	if count != 0 {
		t.Error("expected migrations table to be dropped after rollback")
	}

	// Check that accounts table is gone
	err = db.Get(&count, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='accounts'")
	if err != nil {
		t.Fatalf("failed to check for accounts table: %v", err)
	}

	if count != 0 {
		t.Error("expected accounts table to be dropped after rollback")
	}
}

func TestRollback_ThenMigrate(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Apply migrations
	if err := Migrate(db); err != nil {
		t.Fatalf("first Migrate failed: %v", err)
	}

	// Rollback
	if err := Rollback(db, 1); err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	// Apply migrations again
	if err := Migrate(db); err != nil {
		t.Fatalf("second Migrate failed: %v", err)
	}

	// Check that everything is back
	var count int
	err := db.Get(&count, "SELECT COUNT(*) FROM currencies")
	if err != nil {
		t.Fatalf("currencies table not recreated: %v", err)
	}

	if count != 4 {
		t.Errorf("expected 4 currencies after re-migration, got %d", count)
	}
}

func TestRollback_NoMigrations(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Create migrations table but don't apply any migrations
	if err := createMigrationsTable(db); err != nil {
		t.Fatalf("failed to create migrations table: %v", err)
	}

	// Rollback should fail
	err := Rollback(db, 1)
	if err == nil {
		t.Error("expected Rollback to fail when no migrations applied")
	}
}

func TestRollback_InvalidSteps(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	tests := []struct {
		name  string
		steps int
	}{
		{"zero steps", 0},
		{"negative steps", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Rollback(db, tt.steps)
			if err == nil {
				t.Error("expected Rollback to fail with invalid steps")
			}
		})
	}
}
