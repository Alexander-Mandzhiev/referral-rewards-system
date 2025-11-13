package test

import (
	"context"
	"testing"

	v1 "referral-rewards-system/internal/api/task/v1"
	serviceMocks "referral-rewards-system/internal/service/mocks"
	"referral-rewards-system/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
)

type APISuite struct {
	suite.Suite
	ctx             context.Context
	taskService     *serviceMocks.TaskService
	referralService *serviceMocks.ReferralService
	api             *v1.API
	router          *gin.Engine
}

func (s *APISuite) SetupSuite() {
	s.ctx = context.Background()
	if err := logger.InitDefault(); err != nil {
		panic(err)
	}

	gin.SetMode(gin.TestMode)
}

func (s *APISuite) SetupTest() {
	s.taskService = serviceMocks.NewTaskService(s.T())
	s.referralService = serviceMocks.NewReferralService(s.T())
	s.api = v1.NewAPI(s.taskService, s.referralService)

	s.router = gin.New()
	tasksGroup := s.router.Group("/tasks")
	{
		tasksGroup.GET("/active", s.api.GetActive)
		tasksGroup.POST("/:id/complete", s.api.CompleteTask)
	}
	usersGroup := s.router.Group("/users")
	{
		usersGroup.POST("/referrer", s.api.SetReferrer)
	}
}

func (s *APISuite) TearDownTest() {
	s.taskService.ExpectedCalls = nil
	s.referralService.ExpectedCalls = nil
}

func TestAPISuite(t *testing.T) {
	suite.Run(t, new(APISuite))
}
