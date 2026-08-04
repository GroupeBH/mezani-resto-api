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

	"gorm.io/gorm"

	"mezani-resto-api/internal/config"
	"mezani-resto-api/pkg/database"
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

	db, err := database.OpenPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("connect postgres", "error", err)
		os.Exit(1)
	}
	sqlDB, err := db.DB()
	if err != nil {
		logger.Error("get postgres connection", "error", err)
		os.Exit(1)
	}
	defer func() { _ = sqlDB.Close() }()

	files, err := migrationFiles("migrations")
	if err != nil {
		logger.Error("read migrations", "error", err)
		os.Exit(1)
	}

	if err := db.WithContext(ctx).Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`).Error; err != nil {
		logger.Error("ensure schema_migrations", "error", err)
		os.Exit(1)
	}

	for _, file := range files {
		version := migrationVersion(file)

		applied, err := isApplied(ctx, db, version)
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

		if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec(string(sql)).Error; err != nil {
				return fmt.Errorf("apply migration: %w", err)
			}
			if err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES (?)`, version).Error; err != nil {
				return fmt.Errorf("record migration: %w", err)
			}
			return nil
		}); err != nil {
			logger.Error("migrate", "version", version, "error", err)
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

func isApplied(ctx context.Context, db *gorm.DB, version string) (bool, error) {
	var applied bool
	if err := db.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = ?)`, version).Scan(&applied).Error; err != nil {
		return false, fmt.Errorf("query schema_migrations: %w", err)
	}
	return applied, nil
}
