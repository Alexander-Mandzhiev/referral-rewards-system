package test

import (
	"errors"
	"time"

	"referral-rewards-system/internal/model"

	"github.com/google/uuid"
)

func (s *ServiceSuite) TestGetActive_Success() {
	tasks := []*model.Task{
		{
			ID:                    uuid.New(),
			Name:                  "Task 1",
			Description:           stringPtr("Description 1"),
			Reward:                100,
			ReferrerRewardPercent: 10,
			IsActive:              true,
			CreatedAt:             time.Now(),
		},
		{
			ID:                    uuid.New(),
			Name:                  "Task 2",
			Description:           stringPtr("Description 2"),
			Reward:                200,
			ReferrerRewardPercent: 15,
			IsActive:              true,
			CreatedAt:             time.Now(),
		},
	}

	s.taskRepo.EXPECT().
		GetActive(s.ctx).
		Return(tasks, nil)

	result, err := s.service.GetActive(s.ctx)

	s.NoError(err)
	s.Equal(tasks, result)
	s.Len(result, 2)
}

func (s *ServiceSuite) TestGetActive_EmptyList() {
	s.taskRepo.EXPECT().
		GetActive(s.ctx).
		Return([]*model.Task{}, nil)

	result, err := s.service.GetActive(s.ctx)

	s.NoError(err)
	s.NotNil(result)
	s.Len(result, 0)
}

func (s *ServiceSuite) TestGetActive_RepositoryError() {
	expectedErr := errors.New("database error")

	s.taskRepo.EXPECT().
		GetActive(s.ctx).
		Return(nil, expectedErr)

	result, err := s.service.GetActive(s.ctx)

	s.Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "failed to get active tasks")
}

func stringPtr(s string) *string {
	return &s
}
