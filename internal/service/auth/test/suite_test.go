package test

import (
	"context"
	"testing"

	"referral-rewards-system/internal/config"
	"referral-rewards-system/internal/repository/mocks"
	"referral-rewards-system/internal/service"
	"referral-rewards-system/internal/service/auth"
	"referral-rewards-system/pkg/logger"

	"github.com/stretchr/testify/suite"
)

type ServiceSuite struct {
	suite.Suite
	ctx            context.Context
	userRepoReader *mocks.UserReader
	userRepoWriter *mocks.UserWriter
	service        service.AuthService
	jwtConfig      config.JWTConfig
}

func (s *ServiceSuite) SetupSuite() {
	s.ctx = context.Background()
	if err := logger.InitDefault(); err != nil {
		panic(err)
	}

	s.jwtConfig = config.JWTConfig{
		SecretKey:   "test-secret-key-min-32-chars-long-for-testing",
		TokenExpiry: 24,
	}
}

func (s *ServiceSuite) SetupTest() {
	s.userRepoReader = mocks.NewUserReader(s.T())
	s.userRepoWriter = mocks.NewUserWriter(s.T())
	s.service = auth.NewService(s.userRepoReader, s.userRepoWriter, s.jwtConfig)
}

func (s *ServiceSuite) TearDownTest() {
	s.userRepoReader.ExpectedCalls = nil
	s.userRepoWriter.ExpectedCalls = nil
}

func TestServiceSuite(t *testing.T) {
	suite.Run(t, new(ServiceSuite))
}
