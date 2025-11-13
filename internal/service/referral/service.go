package referral

import (
	"referral-rewards-system/internal/repository"
	"referral-rewards-system/internal/service"
)

type referralService struct {
	txManager          repository.TxManager
	userRepoReader     repository.UserReader
	userRepoWriter     repository.UserWriter
	transactionRepo    repository.TransactionWriter
	taskRepo           repository.TaskReader
	userTaskRepoWriter repository.UserTaskWriter
}

func NewService(
	txManager repository.TxManager,
	userRepoReader repository.UserReader,
	userRepoWriter repository.UserWriter,
	transactionRepo repository.TransactionWriter,
	taskRepo repository.TaskReader,
	userTaskRepoWriter repository.UserTaskWriter,
) service.ReferralService {
	return &referralService{
		txManager:          txManager,
		userRepoReader:     userRepoReader,
		userRepoWriter:     userRepoWriter,
		transactionRepo:    transactionRepo,
		taskRepo:           taskRepo,
		userTaskRepoWriter: userTaskRepoWriter,
	}
}
