package app

import (
	"context"
	"fmt"

	userV1API "referral-rewards-system/internal/api/user/v1"
	"referral-rewards-system/internal/repository"
	userReaderRepo "referral-rewards-system/internal/repository/user/reader"
	userWriterRepo "referral-rewards-system/internal/repository/user/writer"
	userSocialLinkReaderRepo "referral-rewards-system/internal/repository/user_social_link/reader"
	userTaskReaderRepo "referral-rewards-system/internal/repository/user_task/reader"
	userTaskWriterRepo "referral-rewards-system/internal/repository/user_task/writer"
	"referral-rewards-system/internal/service"
	userService "referral-rewards-system/internal/service/user"
)

type diUser struct {
	*diBase

	userRepoReader       repository.UserReader
	userRepoWriter       repository.UserWriter
	userTaskRepoReader   repository.UserTaskReader
	userTaskRepoWriter   repository.UserTaskWriter
	userSocialLinkReader repository.UserSocialLinkReader

	userService service.UserService

	userAPI *userV1API.API
}

func (d *diUser) UserReader(ctx context.Context) (repository.UserReader, error) {
	if d.userRepoReader == nil {
		pool, err := d.PostgresPool(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get postgres pool: %w", err)
		}

		d.userRepoReader = userReaderRepo.NewRepository(pool)
	}

	return d.userRepoReader, nil
}

func (d *diUser) UserWriter(ctx context.Context) (repository.UserWriter, error) {
	if d.userRepoWriter == nil {
		pool, err := d.PostgresPool(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get postgres pool: %w", err)
		}

		d.userRepoWriter = userWriterRepo.NewRepository(pool)
	}

	return d.userRepoWriter, nil
}

func (d *diUser) UserTaskReader(ctx context.Context) (repository.UserTaskReader, error) {
	if d.userTaskRepoReader == nil {
		pool, err := d.PostgresPool(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get postgres pool: %w", err)
		}

		d.userTaskRepoReader = userTaskReaderRepo.NewRepository(pool)
	}

	return d.userTaskRepoReader, nil
}

func (d *diUser) UserTaskWriter(ctx context.Context) (repository.UserTaskWriter, error) {
	if d.userTaskRepoWriter == nil {
		pool, err := d.PostgresPool(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get postgres pool: %w", err)
		}

		d.userTaskRepoWriter = userTaskWriterRepo.NewRepository(pool)
	}

	return d.userTaskRepoWriter, nil
}

func (d *diUser) UserSocialLinkReader(ctx context.Context) (repository.UserSocialLinkReader, error) {
	if d.userSocialLinkReader == nil {
		pool, err := d.PostgresPool(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get postgres pool: %w", err)
		}

		d.userSocialLinkReader = userSocialLinkReaderRepo.NewRepository(pool)
	}

	return d.userSocialLinkReader, nil
}

func (d *diUser) UserService(
	ctx context.Context,
	taskReader repository.TaskReader,
	transactionReader repository.TransactionReader,
) (service.UserService, error) {
	if d.userService == nil {
		userRepoReader, err := d.UserReader(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get user reader: %w", err)
		}

		userTaskRepoReader, err := d.UserTaskReader(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get user task reader: %w", err)
		}

		userSocialLinkReader, err := d.UserSocialLinkReader(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get user social link reader: %w", err)
		}

		d.userService = userService.NewService(
			userRepoReader,
			taskReader,
			userTaskRepoReader,
			transactionReader,
			userSocialLinkReader,
		)
	}

	return d.userService, nil
}

func (d *diUser) UserV1API(
	ctx context.Context,
	taskReader repository.TaskReader,
	transactionReader repository.TransactionReader,
) (*userV1API.API, error) {
	if d.userAPI == nil {
		userSrv, err := d.UserService(ctx, taskReader, transactionReader)
		if err != nil {
			return nil, fmt.Errorf("failed to get user service: %w", err)
		}

		d.userAPI = userV1API.NewAPI(userSrv)
	}

	return d.userAPI, nil
}
