package app

import (
	"context"
	"fmt"

	authV1API "referral-rewards-system/internal/api/auth/v1"
	"referral-rewards-system/internal/config"
	"referral-rewards-system/internal/repository"
	"referral-rewards-system/internal/service"
	authService "referral-rewards-system/internal/service/auth"
)

type diAuth struct {
	*diBase
	cfg *config.Config

	authService service.AuthService

	authAPI *authV1API.API
}

func (d *diAuth) AuthService(
	ctx context.Context,
	userRepoReader repository.UserReader,
	userRepoWriter repository.UserWriter,
) (service.AuthService, error) {
	if d.authService == nil {
		d.authService = authService.NewService(userRepoReader, userRepoWriter, d.cfg.JWT)
	}

	return d.authService, nil
}

func (d *diAuth) AuthV1API(
	ctx context.Context,
	userRepoReader repository.UserReader,
	userRepoWriter repository.UserWriter,
) (*authV1API.API, error) {
	if d.authAPI == nil {
		authSrv, err := d.AuthService(ctx, userRepoReader, userRepoWriter)
		if err != nil {
			return nil, fmt.Errorf("failed to get auth service: %w", err)
		}

		d.authAPI = authV1API.NewAPI(authSrv, d.cfg)
	}

	return d.authAPI, nil
}
