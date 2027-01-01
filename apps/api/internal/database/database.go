package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WithTenantTx executes fn inside a transaction pinned to the non-superuser projectos_app role
// and transaction-local app.current_org_id so PostgreSQL FORCE ROW LEVEL SECURITY strictly isolates rows.
func WithTenantTx(ctx context.Context, pool *pgxpool.Pool, orgID string, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL ROLE projectos_app`); err != nil {
		return fmt.Errorf("set tenant role: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.current_org_id', $1, true)`, orgID); err != nil {
		return fmt.Errorf("set tenant org context: %w", err)
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Connect creates a configured pgxpool and verifies connectivity.
func Connect(ctx context.Context, databaseURL string, maxConns, minConns int32) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	cfg.MaxConns = maxConns
	cfg.MinConns = minConns
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.HealthCheckPeriod = 30 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

// MigrationFile represents a versioned SQL migration file.
type MigrationFile struct {
	Version string
	Name    string
	UpPath  string
	DnPath  string
}

func loadMigrations(dir string) ([]MigrationFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read migrations dir %s: %w", dir, err)
	}
	byVersion := make(map[string]*MigrationFile)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		name := e.Name()
		parts := strings.SplitN(name, "_", 2)
		if len(parts) < 2 {
			continue
		}
		version := parts[0]
		mf := byVersion[version]
		if mf == nil {
			clean := strings.TrimSuffix(strings.TrimSuffix(parts[1], ".up.sql"), ".down.sql")
			mf = &MigrationFile{Version: version, Name: clean}
			byVersion[version] = mf
		}
		full := filepath.Join(dir, name)
		if strings.HasSuffix(name, ".up.sql") {
			mf.UpPath = full
		} else if strings.HasSuffix(name, ".down.sql") {
			mf.DnPath = full
		}
	}

	versions := make([]string, 0, len(byVersion))
	for v := range byVersion {
		versions = append(versions, v)
	}
	sort.Strings(versions)

	result := make([]MigrationFile, 0, len(versions))
	for _, v := range versions {
		result = append(result, *byVersion[v])
	}
	return result, nil
}

func ensureSchemaMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

// MigrateUp applies all pending *.up.sql migrations in version order inside per-file transactions.
// Uses a PostgreSQL advisory lock so concurrent startups/tests never race on the same migration.
func MigrateUp(ctx context.Context, pool *pgxpool.Pool, dir string) ([]string, error) {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Release()

	const migrationLockID int64 = 784210001
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, migrationLockID); err != nil {
		return nil, fmt.Errorf("acquire migration lock: %w", err)
	}
	defer func() {
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, migrationLockID)
	}()

	if err := ensureSchemaMigrations(ctx, pool); err != nil {
		return nil, err
	}
	files, err := loadMigrations(dir)
	if err != nil {
		return nil, err
	}

	applied := make(map[string]bool)
	rows, err := pool.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}

	var ran []string
	for _, mf := range files {
		if applied[mf.Version] || mf.UpPath == "" {
			continue
		}
		sqlBytes, err := os.ReadFile(mf.UpPath)
		if err != nil {
			return ran, fmt.Errorf("read %s: %w", mf.UpPath, err)
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return ran, err
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return ran, fmt.Errorf("apply migration %s (%s): %w", mf.Version, mf.Name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version, name) VALUES ($1, $2)`, mf.Version, mf.Name); err != nil {
			_ = tx.Rollback(ctx)
			return ran, fmt.Errorf("record migration %s: %w", mf.Version, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return ran, err
		}
		ran = append(ran, mf.Version+"_"+mf.Name)
	}
	return ran, nil
}

// MigrateDown reverts the most recently applied migration (dev/test use only).
func MigrateDown(ctx context.Context, pool *pgxpool.Pool, dir string) (string, error) {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Release()

	const migrationLockID int64 = 784210001
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, migrationLockID); err != nil {
		return "", fmt.Errorf("acquire migration lock: %w", err)
	}
	defer func() {
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, migrationLockID)
	}()

	if err := ensureSchemaMigrations(ctx, pool); err != nil {
		return "", err
	}
	var latest string
	err = pool.QueryRow(ctx, `SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1`).Scan(&latest)
	if err != nil {
		return "", fmt.Errorf("no applied migrations found: %w", err)
	}
	files, err := loadMigrations(dir)
	if err != nil {
		return "", err
	}
	for _, mf := range files {
		if mf.Version != latest {
			continue
		}
		if mf.DnPath == "" {
			return "", fmt.Errorf("migration %s has no down file", latest)
		}
		sqlBytes, err := os.ReadFile(mf.DnPath)
		if err != nil {
			return "", err
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return "", err
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			return "", fmt.Errorf("revert migration %s: %w", latest, err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM schema_migrations WHERE version = $1`, latest); err != nil {
			_ = tx.Rollback(ctx)
			return "", err
		}
		if err := tx.Commit(ctx); err != nil {
			return "", err
		}
		return mf.Version + "_" + mf.Name, nil
	}
	return "", fmt.Errorf("migration file for version %s not found", latest)
}

// MigrationStatus returns applied versions.
func MigrationStatus(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	if err := ensureSchemaMigrations(ctx, pool); err != nil {
		return nil, err
	}
	rows, err := pool.Query(ctx, `SELECT version || '_' || name FROM schema_migrations ORDER BY version ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}
