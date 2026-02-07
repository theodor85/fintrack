package database

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"fintrack/migrations"

	"github.com/jmoiron/sqlx"
)

type migration struct {
	number int
	name   string
	up     string
	down   string
}

// Migrate applies all pending migrations
func Migrate(db *sqlx.DB) error {
	// Ensure migrations table exists
	if err := createMigrationsTable(db); err != nil {
		return err
	}

	// Load all migrations from embedded files
	migrations, err := loadMigrations()
	if err != nil {
		return err
	}

	// Get applied migrations
	applied, err := getAppliedMigrations(db)
	if err != nil {
		return err
	}

	// Apply pending migrations
	for _, m := range migrations {
		if _, exists := applied[m.name]; exists {
			continue
		}

		if err := applyMigration(db, m); err != nil {
			return fmt.Errorf("failed to apply migration %s: %w", m.name, err)
		}
	}

	return nil
}

// Rollback rolls back the last N migrations
func Rollback(db *sqlx.DB, steps int) error {
	if steps <= 0 {
		return fmt.Errorf("steps must be positive")
	}

	// Get applied migrations in reverse order
	var appliedMigrations []struct {
		Name string `db:"name"`
	}
	err := db.Select(&appliedMigrations, "SELECT name FROM migrations ORDER BY id DESC LIMIT ?", steps)
	if err != nil {
		return err
	}

	if len(appliedMigrations) == 0 {
		return fmt.Errorf("no migrations to rollback")
	}

	// Load all migrations
	migrations, err := loadMigrations()
	if err != nil {
		return err
	}

	// Create map for quick lookup
	migrationsMap := make(map[string]migration)
	for _, m := range migrations {
		migrationsMap[m.name] = m
	}

	// Rollback migrations in reverse order
	for _, am := range appliedMigrations {
		m, exists := migrationsMap[am.Name]
		if !exists {
			return fmt.Errorf("migration %s not found in migration files", am.Name)
		}

		if err := rollbackMigration(db, m); err != nil {
			return fmt.Errorf("failed to rollback migration %s: %w", m.name, err)
		}
	}

	return nil
}

func createMigrationsTable(db *sqlx.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS migrations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	return err
}

func loadMigrations() ([]migration, error) {
	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		return nil, err
	}

	migrationsMap := make(map[int]*migration)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}

		// Parse migration number and type
		parts := strings.SplitN(name, "_", 2)
		if len(parts) < 2 {
			continue
		}

		number, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}

		// Read file content
		content, err := migrations.FS.ReadFile(name)
		if err != nil {
			return nil, err
		}

		// Determine if up or down migration
		if strings.HasSuffix(name, ".up.sql") {
			if migrationsMap[number] == nil {
				migrationsMap[number] = &migration{number: number}
			}
			migrationsMap[number].name = strings.TrimSuffix(strings.TrimSuffix(name, ".up.sql"), ".sql")
			migrationsMap[number].up = string(content)
		} else if strings.HasSuffix(name, ".down.sql") {
			if migrationsMap[number] == nil {
				migrationsMap[number] = &migration{number: number}
			}
			migrationsMap[number].name = strings.TrimSuffix(strings.TrimSuffix(name, ".down.sql"), ".sql")
			migrationsMap[number].down = string(content)
		}
	}

	// Convert map to sorted slice
	var migrations []migration
	for _, m := range migrationsMap {
		migrations = append(migrations, *m)
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].number < migrations[j].number
	})

	return migrations, nil
}

func getAppliedMigrations(db *sqlx.DB) (map[string]bool, error) {
	var names []string
	err := db.Select(&names, "SELECT name FROM migrations")
	if err != nil {
		return nil, err
	}

	applied := make(map[string]bool)
	for _, name := range names {
		applied[name] = true
	}

	return applied, nil
}

func applyMigration(db *sqlx.DB, m migration) error {
	tx, err := db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Execute migration SQL
	if _, err := tx.Exec(m.up); err != nil {
		return err
	}

	// Record migration
	if _, err := tx.Exec("INSERT INTO migrations (name) VALUES (?)", m.name); err != nil {
		return err
	}

	return tx.Commit()
}

func rollbackMigration(db *sqlx.DB, m migration) error {
	tx, err := db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Remove migration record BEFORE executing rollback SQL
	// (in case the rollback SQL drops the migrations table)
	if _, err := tx.Exec("DELETE FROM migrations WHERE name = ?", m.name); err != nil {
		return err
	}

	// Execute rollback SQL
	if _, err := tx.Exec(m.down); err != nil {
		return err
	}

	return tx.Commit()
}
