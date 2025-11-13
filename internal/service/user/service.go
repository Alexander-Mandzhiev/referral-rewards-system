package user

import (
	"referral-rewards-system/internal/repository"
	"referral-rewards-system/internal/service"
)

type userService struct {
	userRepoReader  repository.UserReader
	taskRepo        repository.TaskReader
	userTaskRepo    repository.UserTaskReader
	transactionRepo repository.TransactionReader
	socialLinkRepo  repository.UserSocialLinkReader
}

func NewService(
	userRepoReader repository.UserReader,
	taskRepo repository.TaskReader,
	userTaskRepo repository.UserTaskReader,
	transactionRepo repository.TransactionReader,
	socialLinkRepo repository.UserSocialLinkReader,
) service.UserService {
	return &userService{
		userRepoReader:  userRepoReader,
		taskRepo:        taskRepo,
		userTaskRepo:    userTaskRepo,
		transactionRepo: transactionRepo,
		socialLinkRepo:  socialLinkRepo,
	}
}
