package migrator

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"go.uber.org/zap"

	"referral-rewards-system/pkg/logger"
)

type Migrator struct {
	db            *sql.DB
	migrationsDir string
}

func NewMigrator(db *sql.DB, migrationsDir string) *Migrator {
	return &Migrator{
		db:            db,
		migrationsDir: migrationsDir,
	}
}

func (m *Migrator) Up(ctx context.Context) error {
	logger.Info("Applying migrations",
		zap.String("dir", m.migrationsDir),
	)

	driver, err := postgres.WithInstance(m.db, &postgres.Config{})
	if err != nil {
		logger.Error("Failed to create PostgreSQL driver",
			zap.Error(err),
		)
		return fmt.Errorf("create postgres driver: %w", err)
	}

	migrateInstance, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", m.migrationsDir),
		"postgres",
		driver,
	)
	if err != nil {
		logger.Error("Failed to create migrator instance",
			zap.Error(err),
			zap.String("dir", m.migrationsDir),
		)
		return fmt.Errorf("create migrate instance: %w", err)
	}

	if err = migrateInstance.Up(); err != nil && err != migrate.ErrNoChange {
		logger.Error("Failed to apply migrations",
			zap.Error(err),
			zap.String("dir", m.migrationsDir),
		)
		return fmt.Errorf("apply migrations: %w", err)
	}

	if err == migrate.ErrNoChange {
		logger.Info("All migrations already applied",
			zap.String("dir", m.migrationsDir),
		)
		return nil
	}

	logger.Info("All migrations applied successfully",
		zap.String("dir", m.migrationsDir),
	)
	return nil
}
