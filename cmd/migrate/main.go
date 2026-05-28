package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mezani-resto-api/internal/config"
	"mezani-resto-api/internal/platform/postgres"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if cfg.DatabaseURL == "" {
		logger.Error("DATABASE_URL is required")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("connect postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	files, err := migrationFiles("migrations")
	if err != nil {
		logger.Error("read migrations", "error", err)
		os.Exit(1)
	}

	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`); err != nil {
		logger.Error("ensure schema_migrations", "error", err)
		os.Exit(1)
	}

	for _, file := range files {
		version := migrationVersion(file)

		applied, err := isApplied(ctx, pool, version)
		if err != nil {
			logger.Error("check migration", "version", version, "error", err)
			os.Exit(1)
		}
		if applied {
			logger.Info("migration already applied", "version", version)
			continue
		}

		sql, err := os.ReadFile(file)
		if err != nil {
			logger.Error("read migration file", "file", file, "error", err)
			os.Exit(1)
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			logger.Error("begin migration", "version", version, "error", err)
			os.Exit(1)
		}

		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			_ = tx.Rollback(ctx)
			logger.Error("apply migration", "version", version, "error", err)
			os.Exit(1)
		}

		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
			_ = tx.Rollback(ctx)
			logger.Error("record migration", "version", version, "error", err)
			os.Exit(1)
		}

		if err := tx.Commit(ctx); err != nil {
			logger.Error("commit migration", "version", version, "error", err)
			os.Exit(1)
		}

		logger.Info("migration applied", "version", version)
	}
}

func migrationFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	files := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") {
			continue
		}
		files = append(files, filepath.Join(dir, entry.Name()))
	}
	sort.Strings(files)

	return files, nil
}

func migrationVersion(file string) string {
	name := filepath.Base(file)
	return strings.TrimSuffix(name, ".up.sql")
}

func isApplied(ctx context.Context, db *pgxpool.Pool, version string) (bool, error) {
	var applied bool
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, version).Scan(&applied); err != nil {
		return false, fmt.Errorf("query schema_migrations: %w", err)
	}
	return applied, nil
}
