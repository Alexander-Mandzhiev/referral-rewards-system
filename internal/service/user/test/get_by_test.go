package test

import (
	"time"

	"referral-rewards-system/internal/model"

	"github.com/google/uuid"
)

func (s *ServiceSuite) TestGetBy_Success() {
	userID := uuid.New()
	user := &model.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "test@example.com",
		Balance:   100,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	result, err := s.service.GetBy(s.ctx, userID)

	s.NoError(err)
	s.Equal(user, result)
	s.Equal(userID, result.ID)
}

func (s *ServiceSuite) TestGetBy_UserNotFound() {
	userID := uuid.New()

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(nil, model.ErrUserNotFound)

	result, err := s.service.GetBy(s.ctx, userID)

	s.Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "failed to get user")
}

func (s *ServiceSuite) TestGetBy_RepositoryError() {
	userID := uuid.New()

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(nil, model.ErrInternal)

	result, err := s.service.GetBy(s.ctx, userID)

	s.Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "failed to get user")
}
