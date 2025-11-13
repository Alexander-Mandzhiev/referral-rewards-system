package test

import (
	"context"
	"testing"

	"referral-rewards-system/internal/repository/mocks"
	"referral-rewards-system/internal/service"
	"referral-rewards-system/internal/service/referral"
	"referral-rewards-system/pkg/logger"

	"github.com/stretchr/testify/suite"
)

type ServiceSuite struct {
	suite.Suite
	ctx                context.Context
	txManager          *mocks.TxManager
	userRepoReader     *mocks.UserReader
	userRepoWriter     *mocks.UserWriter
	transactionRepo    *mocks.TransactionWriter
	taskRepo           *mocks.TaskReader
	userTaskRepoWriter *mocks.UserTaskWriter
	service            service.ReferralService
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
	s.transactionRepo = mocks.NewTransactionWriter(s.T())
	s.taskRepo = mocks.NewTaskReader(s.T())
	s.userTaskRepoWriter = mocks.NewUserTaskWriter(s.T())
	s.service = referral.NewService(
		s.txManager,
		s.userRepoReader,
		s.userRepoWriter,
		s.transactionRepo,
		s.taskRepo,
		s.userTaskRepoWriter,
	)
}

func (s *ServiceSuite) TearDownTest() {
	s.txManager.ExpectedCalls = nil
	s.userRepoReader.ExpectedCalls = nil
	s.userRepoWriter.ExpectedCalls = nil
	s.transactionRepo.ExpectedCalls = nil
	s.taskRepo.ExpectedCalls = nil
	s.userTaskRepoWriter.ExpectedCalls = nil
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
