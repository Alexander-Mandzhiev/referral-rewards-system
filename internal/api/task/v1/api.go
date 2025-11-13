package v1

import (
	"referral-rewards-system/internal/service"
)

type API struct {
	taskService     service.TaskService
	referralService service.ReferralService
}

func NewAPI(taskService service.TaskService, referralService service.ReferralService) *API {
	return &API{
		taskService:     taskService,
		referralService: referralService,
	}
}
