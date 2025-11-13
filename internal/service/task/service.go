package task

import (
	"referral-rewards-system/internal/repository"
	"referral-rewards-system/internal/service"
)

type taskService struct {
	txManager          repository.TxManager
	userRepoReader     repository.UserReader
	userRepoWriter     repository.UserWriter
	taskRepo           repository.TaskReader
	userTaskRepoReader repository.UserTaskReader
	userTaskRepoWriter repository.UserTaskWriter
	transactionRepo    repository.TransactionWriter
	referralService    service.ReferralService
}

func NewService(
	txManager repository.TxManager,
	userRepoReader repository.UserReader,
	userRepoWriter repository.UserWriter,
	taskRepo repository.TaskReader,
	userTaskRepoReader repository.UserTaskReader,
	userTaskRepoWriter repository.UserTaskWriter,
	transactionRepo repository.TransactionWriter,
	referralService service.ReferralService,
) service.TaskService {
	return &taskService{
		txManager:          txManager,
		userRepoReader:     userRepoReader,
		userRepoWriter:     userRepoWriter,
		taskRepo:           taskRepo,
		userTaskRepoReader: userTaskRepoReader,
		userTaskRepoWriter: userTaskRepoWriter,
		transactionRepo:    transactionRepo,
		referralService:    referralService,
	}
}
