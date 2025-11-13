package test

import (
	"context"
	"testing"

	"referral-rewards-system/internal/repository/mocks"
	"referral-rewards-system/internal/service"
	"referral-rewards-system/internal/service/user"
	"referral-rewards-system/pkg/logger"

	"github.com/stretchr/testify/suite"
)

type ServiceSuite struct {
	suite.Suite
	ctx             context.Context
	userRepoReader  *mocks.UserReader
	taskRepo        *mocks.TaskReader
	userTaskRepo    *mocks.UserTaskReader
	transactionRepo *mocks.TransactionReader
	socialLinkRepo  *mocks.UserSocialLinkReader
	service         service.UserService
}

func (s *ServiceSuite) SetupSuite() {
	s.ctx = context.Background()
	if err := logger.InitDefault(); err != nil {
		panic(err)
	}
}

func (s *ServiceSuite) SetupTest() {
	s.userRepoReader = mocks.NewUserReader(s.T())
	s.taskRepo = mocks.NewTaskReader(s.T())
	s.userTaskRepo = mocks.NewUserTaskReader(s.T())
	s.transactionRepo = mocks.NewTransactionReader(s.T())
	s.socialLinkRepo = mocks.NewUserSocialLinkReader(s.T())
	s.service = user.NewService(
		s.userRepoReader,
		s.taskRepo,
		s.userTaskRepo,
		s.transactionRepo,
		s.socialLinkRepo,
	)
}

func (s *ServiceSuite) TearDownTest() {
	s.userRepoReader.ExpectedCalls = nil
	s.taskRepo.ExpectedCalls = nil
	s.userTaskRepo.ExpectedCalls = nil
	s.transactionRepo.ExpectedCalls = nil
	s.socialLinkRepo.ExpectedCalls = nil
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
