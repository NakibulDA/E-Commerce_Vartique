// Package database connects to PostgreSQL, applies migrations and loads seed data.
package database

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/NakibulDA/E-Commerce_Vartique/backend/migrations"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect opens a pooled GORM connection, retrying while the database starts up.
func Connect(dsn string, debug bool) (*gorm.DB, error) {
	lvl := logger.Warn
	if debug {
		lvl = logger.Info
	}
	var db *gorm.DB
	var err error
	for i := 0; i < 30; i++ {
		lg := logger.New(log.New(os.Stdout, "", log.LstdFlags), logger.Config{SlowThreshold: 500 * time.Millisecond, LogLevel: lvl, IgnoreRecordNotFoundError: true})
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: lg, TranslateError: true})
		if err == nil {
			sqlDB, _ := db.DB()
			if err = sqlDB.Ping(); err == nil {
				sqlDB.SetMaxOpenConns(25)
				sqlDB.SetMaxIdleConns(5)
				sqlDB.SetConnMaxLifetime(30 * time.Minute)
				return db, nil
			}
		}
		slog.Info("waiting for database", "err", err)
		time.Sleep(2 * time.Second)
	}
	return nil, fmt.Errorf("connect database: %w", err)
}

// Migrate applies pending *.up.sql migrations in version order, each in its own transaction.
func Migrate(db *gorm.DB) error {
	if err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (version VARCHAR(255) PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`).Error; err != nil {
		return err
	}
	// Serialize concurrent instances.
	if err := db.Exec(`SELECT pg_advisory_lock(727001)`).Error; err != nil {
		return err
	}
	defer db.Exec(`SELECT pg_advisory_unlock(727001)`)

	files, err := fs.Glob(migrations.FS, "*.up.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		version := strings.TrimSuffix(f, ".up.sql")
		var n int64
		db.Raw(`SELECT count(*) FROM schema_migrations WHERE version = ?`, version).Scan(&n)
		if n > 0 {
			continue
		}
		body, err := migrations.FS.ReadFile(f)
		if err != nil {
			return err
		}
		err = db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec(string(body)).Error; err != nil {
				return fmt.Errorf("migration %s: %w", f, err)
			}
			return tx.Exec(`INSERT INTO schema_migrations (version) VALUES (?)`, version).Error
		})
		if err != nil {
			return err
		}
		slog.Info("applied migration", "version", version)
	}
	return nil
}

// Rollback reverts the most recent migration using its *.down.sql file.
func Rollback(db *gorm.DB) error {
	var version string
	if err := db.Raw(`SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1`).Scan(&version).Error; err != nil || version == "" {
		return fmt.Errorf("nothing to roll back")
	}
	body, err := migrations.FS.ReadFile(version + ".down.sql")
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(string(body)).Error; err != nil {
			return err
		}
		return tx.Exec(`DELETE FROM schema_migrations WHERE version = ?`, version).Error
	})
}

// Seed executes every *.sql file in dir (alphabetical). Seed files are written to be idempotent.
func Seed(ctx context.Context, db *gorm.DB, dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		body, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if err := db.WithContext(ctx).Exec(string(body)).Error; err != nil {
			return fmt.Errorf("seed %s: %w", filepath.Base(f), err)
		}
		slog.Info("seeded", "file", filepath.Base(f))
	}
	return nil
}
