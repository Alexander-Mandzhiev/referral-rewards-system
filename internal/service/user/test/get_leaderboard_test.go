package test

import (
	"errors"
	"time"

	"referral-rewards-system/internal/model"

	"github.com/google/uuid"
)

func (s *ServiceSuite) TestGetLeaderboard_Success() {
	users := []*model.User{
		{
			ID:        uuid.New(),
			Username:  "user1",
			Email:     "user1@example.com",
			Balance:   1000,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			Username:  "user2",
			Email:     "user2@example.com",
			Balance:   500,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	limit := 10
	offset := 0

	s.userRepoReader.EXPECT().
		GetLeaderboard(s.ctx, limit, offset).
		Return(users, nil)

	result, err := s.service.GetLeaderboard(s.ctx, limit, offset)

	s.NoError(err)
	s.Equal(users, result)
	s.Len(result, 2)
}

func (s *ServiceSuite) TestGetLeaderboard_EmptyList() {
	limit := 10
	offset := 0

	s.userRepoReader.EXPECT().
		GetLeaderboard(s.ctx, limit, offset).
		Return([]*model.User{}, nil)

	result, err := s.service.GetLeaderboard(s.ctx, limit, offset)

	s.NoError(err)
	s.NotNil(result)
	s.Len(result, 0)
}

func (s *ServiceSuite) TestGetLeaderboard_RepositoryError() {
	limit := 10
	offset := 0
	expectedErr := errors.New("database error")

	s.userRepoReader.EXPECT().
		GetLeaderboard(s.ctx, limit, offset).
		Return(nil, expectedErr)

	result, err := s.service.GetLeaderboard(s.ctx, limit, offset)

	s.Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "failed to get leaderboard")
}
