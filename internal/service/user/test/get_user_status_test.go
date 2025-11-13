package test

import (
	"context"
	"errors"
	"time"

	"referral-rewards-system/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

func (s *ServiceSuite) TestGetUserStatus_Success() {
	userID := uuid.New()
	referrerID := uuid.New()
	limit := 10
	offset := 0

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		Balance:    1000,
		ReferrerID: &referrerID,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	referrer := &model.User{
		ID:        referrerID,
		Username:  "referrer",
		Email:     "referrer@example.com",
		Balance:   500,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	taskID := uuid.New()
	task := &model.Task{
		ID:        taskID,
		Name:      "Test Task",
		Reward:    100,
		IsActive:  true,
		CreatedAt: time.Now(),
	}

	tasks := []*model.UserTaskWithDetails{
		{
			UserTask: &model.UserTask{
				UserID:       userID,
				TaskID:       taskID,
				Status:       model.UserTaskStatusCompleted,
				RewardEarned: 100,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			},
			Task: task,
		},
	}

	transactions := []*model.Transaction{
		{
			ID:          uuid.New(),
			UserID:      userID,
			Type:        model.TransactionTypeTaskCompletion,
			Amount:      100,
			Description: stringPtr("Task completion"),
			CreatedAt:   time.Now(),
		},
	}

	socialLinks := []*model.UserSocialLink{
		{
			UserID:    userID,
			Platform:  "telegram",
			Username:  "testuser",
			CreatedAt: time.Now(),
		},
	}

	totalEarned := 1000
	referralsCount := 5

	s.userRepoReader.EXPECT().
		GetByWithReferrer(mock.Anything, userID).
		Return(user, referrer, nil)

	s.userTaskRepo.EXPECT().
		GetByUserIDWithDetails(mock.Anything, userID).
		Return(tasks, nil)

	s.transactionRepo.EXPECT().
		GetByUserID(mock.Anything, userID, limit, offset).
		Return(transactions, nil)

	s.socialLinkRepo.EXPECT().
		GetByUserID(mock.Anything, userID).
		Return(socialLinks, nil)

	s.transactionRepo.EXPECT().
		GetTotalEarned(mock.Anything, userID).
		Return(totalEarned, nil)

	s.userRepoReader.EXPECT().
		GetReferralsCount(mock.Anything, userID).
		Return(referralsCount, nil)

	result, err := s.service.GetUserStatus(s.ctx, userID, limit, offset)

	s.NoError(err)
	s.NotNil(result)
	s.Equal(user, result.User)
	s.Equal(referrer, result.Referrer)
	s.Equal(tasks, result.Tasks)
	s.Equal(transactions, result.Transactions)
	s.Equal(socialLinks, result.SocialLinks)
	s.Equal(totalEarned, result.TotalEarned)
	s.Equal(referralsCount, result.TotalReferrals)
}

func (s *ServiceSuite) TestGetUserStatus_UserNotFound() {
	userID := uuid.New()
	limit := 10
	offset := 0

	s.userRepoReader.EXPECT().
		GetByWithReferrer(mock.Anything, userID).
		Return(nil, nil, model.ErrUserNotFound)

	s.userTaskRepo.EXPECT().
		GetByUserIDWithDetails(mock.Anything, userID).
		Return(nil, nil).Maybe()

	s.transactionRepo.EXPECT().
		GetByUserID(mock.Anything, userID, limit, offset).
		Return(nil, nil).Maybe()

	s.socialLinkRepo.EXPECT().
		GetByUserID(mock.Anything, userID).
		Return(nil, nil).Maybe()

	s.transactionRepo.EXPECT().
		GetTotalEarned(mock.Anything, userID).
		Return(0, nil).Maybe()

	s.userRepoReader.EXPECT().
		GetReferralsCount(mock.Anything, userID).
		Return(0, nil).Maybe()

	result, err := s.service.GetUserStatus(s.ctx, userID, limit, offset)

	s.Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "failed to get user with referrer")
}

func (s *ServiceSuite) TestGetUserStatus_TasksError() {
	userID := uuid.New()
	limit := 10
	offset := 0

	user := &model.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "test@example.com",
		Balance:   1000,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	expectedErr := errors.New("database error")

	s.userRepoReader.EXPECT().
		GetByWithReferrer(mock.Anything, userID).
		Return(user, nil, nil)

	s.userTaskRepo.EXPECT().
		GetByUserIDWithDetails(mock.Anything, userID).
		Return(nil, expectedErr)

	s.transactionRepo.EXPECT().
		GetByUserID(mock.Anything, userID, limit, offset).
		Return([]*model.Transaction{}, nil)

	s.socialLinkRepo.EXPECT().
		GetByUserID(mock.Anything, userID).
		Return([]*model.UserSocialLink{}, nil)

	s.transactionRepo.EXPECT().
		GetTotalEarned(mock.Anything, userID).
		Return(0, nil)

	s.userRepoReader.EXPECT().
		GetReferralsCount(mock.Anything, userID).
		Return(0, nil)

	result, err := s.service.GetUserStatus(s.ctx, userID, limit, offset)

	s.Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "failed to get user tasks")
}

func (s *ServiceSuite) TestGetUserStatus_TransactionsError() {
	userID := uuid.New()
	limit := 10
	offset := 0

	user := &model.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "test@example.com",
		Balance:   1000,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tasks := []*model.UserTaskWithDetails{}

	expectedErr := errors.New("database error")

	s.userRepoReader.EXPECT().
		GetByWithReferrer(mock.Anything, userID).
		Return(user, nil, nil)

	s.userTaskRepo.EXPECT().
		GetByUserIDWithDetails(mock.Anything, userID).
		Return(tasks, nil)

	s.transactionRepo.EXPECT().
		GetByUserID(mock.Anything, userID, limit, offset).
		Return(nil, expectedErr)

	s.socialLinkRepo.EXPECT().
		GetByUserID(mock.Anything, userID).
		Return([]*model.UserSocialLink{}, nil)

	s.transactionRepo.EXPECT().
		GetTotalEarned(mock.Anything, userID).
		Return(0, nil)

	s.userRepoReader.EXPECT().
		GetReferralsCount(mock.Anything, userID).
		Return(0, nil)

	result, err := s.service.GetUserStatus(s.ctx, userID, limit, offset)

	s.Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "failed to get transactions")
}

func (s *ServiceSuite) TestGetUserStatus_SocialLinksError() {
	userID := uuid.New()
	limit := 10
	offset := 0

	user := &model.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "test@example.com",
		Balance:   1000,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tasks := []*model.UserTaskWithDetails{}
	transactions := []*model.Transaction{}

	expectedErr := errors.New("database error")

	s.userRepoReader.EXPECT().
		GetByWithReferrer(mock.Anything, userID).
		Return(user, nil, nil)

	s.userTaskRepo.EXPECT().
		GetByUserIDWithDetails(mock.Anything, userID).
		Return(tasks, nil)

	s.transactionRepo.EXPECT().
		GetByUserID(mock.Anything, userID, limit, offset).
		Return(transactions, nil)

	s.socialLinkRepo.EXPECT().
		GetByUserID(mock.Anything, userID).
		Return(nil, expectedErr)

	s.transactionRepo.EXPECT().
		GetTotalEarned(mock.Anything, userID).
		Return(0, nil)

	s.userRepoReader.EXPECT().
		GetReferralsCount(mock.Anything, userID).
		Return(0, nil)

	result, err := s.service.GetUserStatus(s.ctx, userID, limit, offset)

	s.Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "failed to get social links")
}

func (s *ServiceSuite) TestGetUserStatus_TotalEarnedError() {
	userID := uuid.New()
	limit := 10
	offset := 0

	user := &model.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "test@example.com",
		Balance:   1000,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tasks := []*model.UserTaskWithDetails{}
	transactions := []*model.Transaction{}
	socialLinks := []*model.UserSocialLink{}

	expectedErr := errors.New("database error")

	s.userRepoReader.EXPECT().
		GetByWithReferrer(mock.Anything, userID).
		Return(user, nil, nil)

	s.userTaskRepo.EXPECT().
		GetByUserIDWithDetails(mock.Anything, userID).
		Return(tasks, nil)

	s.transactionRepo.EXPECT().
		GetByUserID(mock.Anything, userID, limit, offset).
		Return(transactions, nil)

	s.socialLinkRepo.EXPECT().
		GetByUserID(mock.Anything, userID).
		Return(socialLinks, nil)

	s.transactionRepo.EXPECT().
		GetTotalEarned(mock.Anything, userID).
		Return(0, expectedErr)

	s.userRepoReader.EXPECT().
		GetReferralsCount(mock.Anything, userID).
		Return(0, nil)

	result, err := s.service.GetUserStatus(s.ctx, userID, limit, offset)

	s.Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "failed to get total earned")
}

func (s *ServiceSuite) TestGetUserStatus_ReferralsCountError() {
	userID := uuid.New()
	limit := 10
	offset := 0

	user := &model.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "test@example.com",
		Balance:   1000,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tasks := []*model.UserTaskWithDetails{}
	transactions := []*model.Transaction{}
	socialLinks := []*model.UserSocialLink{}

	expectedErr := errors.New("database error")

	s.userRepoReader.EXPECT().
		GetByWithReferrer(mock.Anything, userID).
		Return(user, nil, nil)

	s.userTaskRepo.EXPECT().
		GetByUserIDWithDetails(mock.Anything, userID).
		Return(tasks, nil)

	s.transactionRepo.EXPECT().
		GetByUserID(mock.Anything, userID, limit, offset).
		Return(transactions, nil)

	s.socialLinkRepo.EXPECT().
		GetByUserID(mock.Anything, userID).
		Return(socialLinks, nil)

	s.transactionRepo.EXPECT().
		GetTotalEarned(mock.Anything, userID).
		Return(1000, nil)

	s.userRepoReader.EXPECT().
		GetReferralsCount(mock.Anything, userID).
		Return(0, expectedErr)

	result, err := s.service.GetUserStatus(s.ctx, userID, limit, offset)

	s.Error(err)
	s.Nil(result)
	s.Contains(err.Error(), "failed to get referrals count")
}

func (s *ServiceSuite) TestGetUserStatus_ContextCancellation() {
	userID := uuid.New()
	limit := 10
	offset := 0

	ctx, cancel := context.WithCancel(s.ctx)
	cancel()

	s.userRepoReader.EXPECT().
		GetByWithReferrer(mock.Anything, userID).
		Return(nil, nil, nil).Maybe()

	s.userTaskRepo.EXPECT().
		GetByUserIDWithDetails(mock.Anything, userID).
		Return(nil, nil).Maybe()

	s.transactionRepo.EXPECT().
		GetByUserID(mock.Anything, userID, limit, offset).
		Return(nil, nil).Maybe()

	s.socialLinkRepo.EXPECT().
		GetByUserID(mock.Anything, userID).
		Return(nil, nil).Maybe()

	s.transactionRepo.EXPECT().
		GetTotalEarned(mock.Anything, userID).
		Return(0, nil).Maybe()

	s.userRepoReader.EXPECT().
		GetReferralsCount(mock.Anything, userID).
		Return(0, nil).Maybe()

	result, err := s.service.GetUserStatus(ctx, userID, limit, offset)

	s.Error(err)
	s.Nil(result)
	s.Equal(context.Canceled, err)
}

func stringPtr(s string) *string {
	return &s
}
