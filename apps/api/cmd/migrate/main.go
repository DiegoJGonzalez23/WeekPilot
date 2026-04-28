package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/diegogonzalez/weekpilot/apps/api/internal/config"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type migration struct {
	Version  int64
	Name     string
	UpPath   string
	DownPath string
}

func main() {
	cfg := config.FromEnv()

	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	migrationsDir, err := resolveMigrationsDir()
	if err != nil {
		log.Fatalf("failed to resolve migrations directory: %v", err)
	}

	migrations, err := loadMigrations(migrationsDir)
	if err != nil {
		log.Fatalf("failed to load migrations: %v", err)
	}

	ctx := context.Background()
	if err := ensureSchemaMigrationsTable(ctx, db); err != nil {
		log.Fatalf("failed to prepare schema migrations table: %v", err)
	}

	switch command {
	case "up":
		if err := applyUpMigrations(ctx, db, migrations); err != nil {
			log.Fatalf("migration up failed: %v", err)
		}
	case "down":
		if err := applyDownMigration(ctx, db, migrations); err != nil {
			log.Fatalf("migration down failed: %v", err)
		}
	case "status":
		if err := printStatus(ctx, db, migrations); err != nil {
			log.Fatalf("migration status failed: %v", err)
		}
	default:
		log.Fatalf("unsupported migration command %q; expected up, down, or status", command)
	}

	fmt.Printf("migration command %q completed\n", command)
}

func ensureSchemaMigrationsTable(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version BIGINT PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

func applyUpMigrations(ctx context.Context, db *sql.DB, migrations []migration) error {
	applied, err := appliedVersions(ctx, db)
	if err != nil {
		return err
	}

	for _, m := range migrations {
		if applied[m.Version] {
			continue
		}

		sqlText, err := os.ReadFile(m.UpPath)
		if err != nil {
			return err
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, string(sqlText)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply version %d: %w", m.Version, err)
		}

		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO schema_migrations (version, name) VALUES ($1, $2)`,
			m.Version,
			m.Name,
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record version %d: %w", m.Version, err)
		}

		if err := tx.Commit(); err != nil {
			return err
		}

		fmt.Printf("applied %06d_%s\n", m.Version, m.Name)
	}

	return nil
}

func applyDownMigration(ctx context.Context, db *sql.DB, migrations []migration) error {
	applied, err := appliedVersions(ctx, db)
	if err != nil {
		return err
	}

	for i := len(migrations) - 1; i >= 0; i-- {
		m := migrations[i]
		if !applied[m.Version] {
			continue
		}

		if m.DownPath == "" {
			return fmt.Errorf("no down migration found for version %d", m.Version)
		}

		sqlText, err := os.ReadFile(m.DownPath)
		if err != nil {
			return err
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, string(sqlText)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("rollback version %d: %w", m.Version, err)
		}

		if _, err := tx.ExecContext(ctx, `DELETE FROM schema_migrations WHERE version = $1`, m.Version); err != nil {
			_ = tx.Rollback()
			return err
		}

		if err := tx.Commit(); err != nil {
			return err
		}

		fmt.Printf("rolled back %06d_%s\n", m.Version, m.Name)
		return nil
	}

	fmt.Println("no applied migrations to roll back")
	return nil
}

func printStatus(ctx context.Context, db *sql.DB, migrations []migration) error {
	applied, err := appliedVersions(ctx, db)
	if err != nil {
		return err
	}

	for _, m := range migrations {
		state := "pending"
		if applied[m.Version] {
			state = "applied"
		}

		fmt.Printf("%06d %-8s %s\n", m.Version, state, m.Name)
	}

	return nil
}

func appliedVersions(ctx context.Context, db *sql.DB) (map[int64]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	versions := make(map[int64]bool)
	for rows.Next() {
		var version int64
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		versions[version] = true
	}

	return versions, rows.Err()
}

func loadMigrations(dir string) ([]migration, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	loaded := make(map[int64]migration)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		version, name, direction, ok := parseMigrationFilename(entry.Name())
		if !ok {
			continue
		}

		current := loaded[version]
		current.Version = version
		current.Name = name

		fullPath := filepath.Join(dir, entry.Name())
		if direction == "up" {
			current.UpPath = fullPath
		} else {
			current.DownPath = fullPath
		}

		loaded[version] = current
	}

	migrations := make([]migration, 0, len(loaded))
	for _, m := range loaded {
		if m.UpPath == "" {
			return nil, fmt.Errorf("missing up migration for version %d", m.Version)
		}
		migrations = append(migrations, m)
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations, nil
}

func parseMigrationFilename(filename string) (int64, string, string, bool) {
	if !strings.HasSuffix(filename, ".sql") {
		return 0, "", "", false
	}

	base := strings.TrimSuffix(filename, ".sql")
	parts := strings.Split(base, ".")
	if len(parts) != 2 {
		return 0, "", "", false
	}

	direction := parts[1]
	if direction != "up" && direction != "down" {
		return 0, "", "", false
	}

	nameParts := strings.SplitN(parts[0], "_", 2)
	if len(nameParts) != 2 {
		return 0, "", "", false
	}

	version, err := strconv.ParseInt(nameParts[0], 10, 64)
	if err != nil {
		return 0, "", "", false
	}

	return version, nameParts[1], direction, true
}

func resolveMigrationsDir() (string, error) {
	if value := os.Getenv("MIGRATIONS_DIR"); value != "" {
		return value, nil
	}

	workingDir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	candidates := []string{
		filepath.Join(workingDir, "../../db/migrations"),
		filepath.Join(workingDir, "../db/migrations"),
		filepath.Join(workingDir, "db/migrations"),
	}

	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil && info.IsDir() {
			return candidate, nil
		}
	}

	return "", errors.New("db/migrations not found; set MIGRATIONS_DIR explicitly")
}
