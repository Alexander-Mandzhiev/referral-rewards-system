package app

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/stdlib"

	authV1API "referral-rewards-system/internal/api/auth/v1"
	taskV1API "referral-rewards-system/internal/api/task/v1"
	userV1API "referral-rewards-system/internal/api/user/v1"
	"referral-rewards-system/internal/config"
	"referral-rewards-system/internal/repository"
	transactionReaderRepo "referral-rewards-system/internal/repository/transaction/reader"
	transactionWriterRepo "referral-rewards-system/internal/repository/transaction/writer"
	txManagerRepo "referral-rewards-system/internal/repository/tx_manager"
	"referral-rewards-system/internal/service"
	referralService "referral-rewards-system/internal/service/referral"
	"referral-rewards-system/pkg/migrator"
)

type diContainer struct {
	*diBase
	*diUser
	*diTask
	*diAuth

	transactionReader repository.TransactionReader
	transactionWriter repository.TransactionWriter
	txManager         repository.TxManager

	referralService service.ReferralService
}

func NewDiContainer(cfg *config.Config) *diContainer {
	base := &diBase{cfg: cfg}
	return &diContainer{
		diBase: base,
		diUser: &diUser{diBase: base},
		diTask: &diTask{diBase: base},
		diAuth: &diAuth{diBase: base, cfg: cfg},
	}
}

func (d *diContainer) TransactionReader(ctx context.Context) (repository.TransactionReader, error) {
	if d.transactionReader == nil {
		pool, err := d.PostgresPool(ctx)
		if err != nil {
			return nil, err
		}

		d.transactionReader = transactionReaderRepo.NewRepository(pool)
	}

	return d.transactionReader, nil
}

func (d *diContainer) TransactionWriter(ctx context.Context) (repository.TransactionWriter, error) {
	if d.transactionWriter == nil {
		pool, err := d.PostgresPool(ctx)
		if err != nil {
			return nil, err
		}

		d.transactionWriter = transactionWriterRepo.NewRepository(pool)
	}

	return d.transactionWriter, nil
}

func (d *diContainer) TxManager(ctx context.Context) (repository.TxManager, error) {
	if d.txManager == nil {
		pool, err := d.PostgresPool(ctx)
		if err != nil {
			return nil, err
		}

		d.txManager = txManagerRepo.NewTxManager(pool)
	}

	return d.txManager, nil
}

func (d *diContainer) ReferralService(
	ctx context.Context,
	userRepoReader repository.UserReader,
	userRepoWriter repository.UserWriter,
	transactionWriter repository.TransactionWriter,
	taskReader repository.TaskReader,
	userTaskRepoWriter repository.UserTaskWriter,
) (service.ReferralService, error) {
	if d.referralService == nil {
		txManager, err := d.TxManager(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get tx manager: %w", err)
		}

		d.referralService = referralService.NewService(txManager, userRepoReader, userRepoWriter, transactionWriter, taskReader, userTaskRepoWriter)
	}

	return d.referralService, nil
}

func (d *diContainer) AuthV1API(ctx context.Context) (*authV1API.API, error) {
	userRepoReader, err := d.UserReader(ctx)
	if err != nil {
		return nil, err
	}
	userRepoWriter, err := d.UserWriter(ctx)
	if err != nil {
		return nil, err
	}
	return d.diAuth.AuthV1API(ctx, userRepoReader, userRepoWriter)
}

func (d *diContainer) UserV1API(ctx context.Context) (*userV1API.API, error) {
	taskReader, err := d.TaskReader(ctx)
	if err != nil {
		return nil, err
	}
	transactionReader, err := d.TransactionReader(ctx)
	if err != nil {
		return nil, err
	}
	return d.diUser.UserV1API(ctx, taskReader, transactionReader)
}

func (d *diContainer) TaskV1API(ctx context.Context) (*taskV1API.API, error) {
	userRepoReader, err := d.UserReader(ctx)
	if err != nil {
		return nil, err
	}
	userRepoWriter, err := d.UserWriter(ctx)
	if err != nil {
		return nil, err
	}
	userTaskRepoReader, err := d.UserTaskReader(ctx)
	if err != nil {
		return nil, err
	}
	userTaskRepoWriter, err := d.UserTaskWriter(ctx)
	if err != nil {
		return nil, err
	}
	transactionWriter, err := d.TransactionWriter(ctx)
	if err != nil {
		return nil, err
	}
	taskReader, err := d.diTask.TaskReader(ctx)
	if err != nil {
		return nil, err
	}
	referralSrv, err := d.ReferralService(ctx, userRepoReader, userRepoWriter, transactionWriter, taskReader, userTaskRepoWriter)
	if err != nil {
		return nil, err
	}
	return d.diTask.TaskV1API(ctx, userRepoReader, userRepoWriter, userTaskRepoReader, userTaskRepoWriter, transactionWriter, referralSrv)
}

func (d *diContainer) RunMigrations(ctx context.Context) error {
	pool, err := d.PostgresPool(ctx)
	if err != nil {
		return fmt.Errorf("get postgres pool: %w", err)
	}

	connConfig := pool.Config().ConnConfig
	db := stdlib.OpenDB(*connConfig)
	defer db.Close()

	migrationsDir := "migrations"
	migratorInstance := migrator.NewMigrator(db, migrationsDir)

	if err = migratorInstance.Up(ctx); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}
