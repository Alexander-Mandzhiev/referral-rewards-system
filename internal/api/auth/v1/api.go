package v1

import (
	"referral-rewards-system/internal/config"
	"referral-rewards-system/internal/service"
)

type API struct {
	authService service.AuthService
	cfg         *config.Config
}

func NewAPI(authService service.AuthService, cfg *config.Config) *API {
	return &API{
		authService: authService,
		cfg:         cfg,
	}
}
