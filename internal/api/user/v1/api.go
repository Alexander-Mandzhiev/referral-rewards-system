package v1

import (
	"referral-rewards-system/internal/service"
)

type API struct {
	userService service.UserService
}

func NewAPI(userService service.UserService) *API {
	return &API{
		userService: userService,
	}
}
