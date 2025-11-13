package test

import (
	"context"
	"testing"

	"referral-rewards-system/internal/repository/mocks"
	"referral-rewards-system/internal/service"
	serviceMocks "referral-rewards-system/internal/service/mocks"
	"referral-rewards-system/internal/service/task"
	"referral-rewards-system/pkg/logger"

	"github.com/stretchr/testify/suite"
)

type ServiceSuite struct {
	suite.Suite
	ctx                context.Context
	txManager          *mocks.TxManager
	userRepoReader     *mocks.UserReader
	userRepoWriter     *mocks.UserWriter
	taskRepo           *mocks.TaskReader
	userTaskRepoReader *mocks.UserTaskReader
	userTaskRepoWriter *mocks.UserTaskWriter
	transactionRepo    *mocks.TransactionWriter
	referralService    *serviceMocks.ReferralService
	service            service.TaskService
}

func (s *ServiceSuite) SetupSuite() {
	s.ctx = context.Background()
	if err := logger.InitDefault(); err != nil {
		panic(err)
	}
}

func (s *ServiceSuite) SetupTest() {
	s.txManager = mocks.NewTxManager(s.T())
	s.userRepoReader = mocks.NewUserReader(s.T())
	s.userRepoWriter = mocks.NewUserWriter(s.T())
	s.taskRepo = mocks.NewTaskReader(s.T())
	s.userTaskRepoReader = mocks.NewUserTaskReader(s.T())
	s.userTaskRepoWriter = mocks.NewUserTaskWriter(s.T())
	s.transactionRepo = mocks.NewTransactionWriter(s.T())
	s.referralService = serviceMocks.NewReferralService(s.T())
	s.service = task.NewService(
		s.txManager,
		s.userRepoReader,
		s.userRepoWriter,
		s.taskRepo,
		s.userTaskRepoReader,
		s.userTaskRepoWriter,
		s.transactionRepo,
		s.referralService,
	)
}

func (s *ServiceSuite) TearDownTest() {
	s.txManager.ExpectedCalls = nil
	s.userRepoReader.ExpectedCalls = nil
	s.userRepoWriter.ExpectedCalls = nil
	s.taskRepo.ExpectedCalls = nil
	s.userTaskRepoReader.ExpectedCalls = nil
	s.userTaskRepoWriter.ExpectedCalls = nil
	s.transactionRepo.ExpectedCalls = nil
	s.referralService.ExpectedCalls = nil
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
