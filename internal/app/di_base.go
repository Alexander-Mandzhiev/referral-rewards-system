package app

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"referral-rewards-system/internal/config"
	"referral-rewards-system/pkg/closer"
	"referral-rewards-system/pkg/database"
	"referral-rewards-system/pkg/logger"
)

type diBase struct {
	cfg          *config.Config
	postgresPool *pgxpool.Pool
}

func (d *diBase) PostgresPool(ctx context.Context) (*pgxpool.Pool, error) {
	if d.postgresPool == nil {
		dsn := d.cfg.Database.DSN()
		if dsn == "" {
			return nil, fmt.Errorf("postgres dsn is empty")
		}

		pool, err := database.NewPool(ctx, dsn)
		if err != nil {
			return nil, fmt.Errorf("create postgres pool failed: %w", err)
		}

		closer.AddNamed("PostgreSQL pool", func(ctx context.Context) error {
			logger.Info("Closing PostgreSQL pool")
			pool.Close()
			return nil
		})

		logger.Info("PostgreSQL pool created")
		d.postgresPool = pool
	}

	return d.postgresPool, nil
}
