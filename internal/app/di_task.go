package app

import (
	"context"
	"fmt"

	taskV1API "referral-rewards-system/internal/api/task/v1"
	"referral-rewards-system/internal/repository"
	taskReaderRepo "referral-rewards-system/internal/repository/task/reader"
	txManagerRepo "referral-rewards-system/internal/repository/tx_manager"
	"referral-rewards-system/internal/service"
	taskService "referral-rewards-system/internal/service/task"
)

type diTask struct {
	*diBase

	taskReader repository.TaskReader

	taskService service.TaskService

	taskAPI *taskV1API.API
}

func (d *diTask) TaskReader(ctx context.Context) (repository.TaskReader, error) {
	if d.taskReader == nil {
		pool, err := d.PostgresPool(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get postgres pool: %w", err)
		}

		d.taskReader = taskReaderRepo.NewRepository(pool)
	}

	return d.taskReader, nil
}

func (d *diTask) TaskService(
	ctx context.Context,
	userRepoReader repository.UserReader,
	userRepoWriter repository.UserWriter,
	userTaskRepoReader repository.UserTaskReader,
	userTaskRepoWriter repository.UserTaskWriter,
	transactionWriter repository.TransactionWriter,
	referralService service.ReferralService,
) (service.TaskService, error) {
	if d.taskService == nil {
		taskReader, err := d.TaskReader(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get task reader: %w", err)
		}

		pool, err := d.PostgresPool(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get postgres pool: %w", err)
		}

		txManager := txManagerRepo.NewTxManager(pool)

		d.taskService = taskService.NewService(
			txManager,
			userRepoReader,
			userRepoWriter,
			taskReader,
			userTaskRepoReader,
			userTaskRepoWriter,
			transactionWriter,
			referralService,
		)
	}

	return d.taskService, nil
}

func (d *diTask) TaskV1API(
	ctx context.Context,
	userRepoReader repository.UserReader,
	userRepoWriter repository.UserWriter,
	userTaskRepoReader repository.UserTaskReader,
	userTaskRepoWriter repository.UserTaskWriter,
	transactionWriter repository.TransactionWriter,
	referralService service.ReferralService,
) (*taskV1API.API, error) {
	if d.taskAPI == nil {
		taskSrv, err := d.TaskService(ctx, userRepoReader, userRepoWriter, userTaskRepoReader, userTaskRepoWriter, transactionWriter, referralService)
		if err != nil {
			return nil, fmt.Errorf("failed to get task service: %w", err)
		}

		d.taskAPI = taskV1API.NewAPI(taskSrv, referralService)
	}

	return d.taskAPI, nil
}
