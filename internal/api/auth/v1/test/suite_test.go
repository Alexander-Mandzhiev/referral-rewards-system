package test

import (
	"context"
	"testing"

	v1 "referral-rewards-system/internal/api/auth/v1"
	"referral-rewards-system/internal/config"
	serviceMocks "referral-rewards-system/internal/service/mocks"
	"referral-rewards-system/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
)

type APISuite struct {
	suite.Suite
	ctx         context.Context
	authService *serviceMocks.AuthService
	api         *v1.API
	router      *gin.Engine
}

func (s *APISuite) SetupSuite() {
	s.ctx = context.Background()
	if err := logger.InitDefault(); err != nil {
		panic(err)
	}

	gin.SetMode(gin.TestMode)
}

func (s *APISuite) SetupTest() {
	s.authService = serviceMocks.NewAuthService(s.T())
	cfg := &config.Config{}
	s.api = v1.NewAPI(s.authService, cfg)

	s.router = gin.New()
	authGroup := s.router.Group("/auth")
	{
		authGroup.POST("/register", s.api.Register)
		authGroup.POST("/login", s.api.Login)
	}
}

func (s *APISuite) TearDownTest() {
	s.authService.ExpectedCalls = nil
}

func TestAPISuite(t *testing.T) {
	suite.Run(t, new(APISuite))
}
