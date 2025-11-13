package test

import (
	"context"
	"testing"

	v1 "referral-rewards-system/internal/api/user/v1"
	serviceMocks "referral-rewards-system/internal/service/mocks"
	"referral-rewards-system/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
)

type APISuite struct {
	suite.Suite
	ctx         context.Context
	userService *serviceMocks.UserService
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
	s.userService = serviceMocks.NewUserService(s.T())
	s.api = v1.NewAPI(s.userService)

	s.router = gin.New()
	usersGroup := s.router.Group("/users")
	{
		usersGroup.GET("/me", s.api.GetMe)
		usersGroup.GET("/:id/status", s.api.GetUserStatus)
		usersGroup.GET("/leaderboard", s.api.GetLeaderboard)
	}
}

func (s *APISuite) TearDownTest() {
	s.userService.ExpectedCalls = nil
}

func TestAPISuite(t *testing.T) {
	suite.Run(t, new(APISuite))
}
