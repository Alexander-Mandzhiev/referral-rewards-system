package test

import (
	"context"
	"errors"
	"time"

	"referral-rewards-system/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/mock"
)

func (s *ServiceSuite) TestCompleteTask_Success_WithoutReferrer() {
	userID := uuid.New()
	taskID := uuid.New()

	task := &model.Task{
		ID:                    taskID,
		Name:                  "Test Task",
		Description:           stringPtr("Test Description"),
		Reward:                100,
		ReferrerRewardPercent: 10,
		IsActive:              true,
		CreatedAt:             time.Now(),
	}

	user := &model.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "test@example.com",
		Balance:   0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	s.taskRepo.EXPECT().
		GetByID(s.ctx, taskID).
		Return(task, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userTaskRepoWriter.EXPECT().
		Create(mock.Anything, mock.Anything, mock.MatchedBy(func(ut *model.UserTask) bool {
			return ut.UserID == userID &&
				ut.TaskID == taskID &&
				ut.Status == model.UserTaskStatusCompleted &&
				ut.RewardEarned == task.Reward
		})).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.MatchedBy(func(t *model.Transaction) bool {
			return t.UserID == userID &&
				t.Type == model.TransactionTypeTaskCompletion &&
				t.Amount == task.Reward &&
				t.Description != nil
		})).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, userID, task.Reward).
		Return(nil)

	err := s.service.CompleteTask(s.ctx, userID, taskID)

	s.NoError(err)
}

func (s *ServiceSuite) TestCompleteTask_Success_WithReferrer() {
	userID := uuid.New()
	referrerID := uuid.New()
	taskID := uuid.New()

	task := &model.Task{
		ID:                    taskID,
		Name:                  "Test Task",
		Description:           stringPtr("Test Description"),
		Reward:                100,
		ReferrerRewardPercent: 10,
		IsActive:              true,
		CreatedAt:             time.Now(),
	}

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		ReferrerID: &referrerID,
		Balance:    0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	referralReward := (task.Reward * task.ReferrerRewardPercent) / 100

	s.taskRepo.EXPECT().
		GetByID(s.ctx, taskID).
		Return(task, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userTaskRepoWriter.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.MatchedBy(func(t *model.Transaction) bool {
			return t.UserID == userID && t.Type == model.TransactionTypeTaskCompletion
		})).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, userID, task.Reward).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.MatchedBy(func(t *model.Transaction) bool {
			return t.UserID == referrerID &&
				t.Type == model.TransactionTypeReferralBonus &&
				t.Amount == referralReward &&
				t.RelatedUserID != nil &&
				*t.RelatedUserID == userID
		})).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, referrerID, referralReward).
		Return(nil)

	err := s.service.CompleteTask(s.ctx, userID, taskID)

	s.NoError(err)
}

func (s *ServiceSuite) TestCompleteTask_TaskNotFound() {
	userID := uuid.New()
	taskID := uuid.New()

	s.taskRepo.EXPECT().
		GetByID(s.ctx, taskID).
		Return(nil, model.ErrNotFound)

	err := s.service.CompleteTask(s.ctx, userID, taskID)

	s.Error(err)
	s.Contains(err.Error(), "failed to get task")
}

func (s *ServiceSuite) TestCompleteTask_TaskNotActive() {
	userID := uuid.New()
	taskID := uuid.New()

	task := &model.Task{
		ID:                    taskID,
		Name:                  "Test Task",
		Reward:                100,
		ReferrerRewardPercent: 10,
		IsActive:              false,
		CreatedAt:             time.Now(),
	}

	s.taskRepo.EXPECT().
		GetByID(s.ctx, taskID).
		Return(task, nil)

	err := s.service.CompleteTask(s.ctx, userID, taskID)

	s.Error(err)
	s.Equal(model.ErrTaskNotActive, err)
}

func (s *ServiceSuite) TestCompleteTask_InvalidReward() {
	userID := uuid.New()
	taskID := uuid.New()

	task := &model.Task{
		ID:                    taskID,
		Name:                  "Test Task",
		Reward:                0,
		ReferrerRewardPercent: 10,
		IsActive:              true,
		CreatedAt:             time.Now(),
	}

	s.taskRepo.EXPECT().
		GetByID(s.ctx, taskID).
		Return(task, nil)

	err := s.service.CompleteTask(s.ctx, userID, taskID)

	s.Error(err)
	s.Equal(model.ErrInvalidAmount, err)
}

func (s *ServiceSuite) TestCompleteTask_UserNotFound() {
	userID := uuid.New()
	taskID := uuid.New()

	task := &model.Task{
		ID:                    taskID,
		Name:                  "Test Task",
		Reward:                100,
		ReferrerRewardPercent: 10,
		IsActive:              true,
		CreatedAt:             time.Now(),
	}

	s.taskRepo.EXPECT().
		GetByID(s.ctx, taskID).
		Return(task, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(nil, model.ErrUserNotFound)

	err := s.service.CompleteTask(s.ctx, userID, taskID)

	s.Error(err)
	s.Contains(err.Error(), "failed to get user")
}

func (s *ServiceSuite) TestCompleteTask_AlreadyCompleted() {
	userID := uuid.New()
	taskID := uuid.New()

	task := &model.Task{
		ID:                    taskID,
		Name:                  "Test Task",
		Reward:                100,
		ReferrerRewardPercent: 10,
		IsActive:              true,
		CreatedAt:             time.Now(),
	}

	user := &model.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "test@example.com",
		Balance:   0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	s.taskRepo.EXPECT().
		GetByID(s.ctx, taskID).
		Return(task, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userTaskRepoWriter.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(model.ErrAlreadyExists)

	err := s.service.CompleteTask(s.ctx, userID, taskID)

	s.Error(err)
	s.Equal(model.ErrTaskAlreadyCompleted, err)
}

func (s *ServiceSuite) TestCompleteTask_CreateUserTaskError() {
	userID := uuid.New()
	taskID := uuid.New()

	task := &model.Task{
		ID:                    taskID,
		Name:                  "Test Task",
		Reward:                100,
		ReferrerRewardPercent: 10,
		IsActive:              true,
		CreatedAt:             time.Now(),
	}

	user := &model.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "test@example.com",
		Balance:   0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	expectedErr := errors.New("database error")

	s.taskRepo.EXPECT().
		GetByID(s.ctx, taskID).
		Return(task, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userTaskRepoWriter.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(expectedErr)

	err := s.service.CompleteTask(s.ctx, userID, taskID)

	s.Error(err)
	s.Contains(err.Error(), "failed to create user task")
}

func (s *ServiceSuite) TestCompleteTask_CreateTransactionError() {
	userID := uuid.New()
	taskID := uuid.New()

	task := &model.Task{
		ID:                    taskID,
		Name:                  "Test Task",
		Reward:                100,
		ReferrerRewardPercent: 10,
		IsActive:              true,
		CreatedAt:             time.Now(),
	}

	user := &model.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "test@example.com",
		Balance:   0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	expectedErr := errors.New("database error")

	s.taskRepo.EXPECT().
		GetByID(s.ctx, taskID).
		Return(task, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userTaskRepoWriter.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(expectedErr)

	err := s.service.CompleteTask(s.ctx, userID, taskID)

	s.Error(err)
	s.Contains(err.Error(), "failed to create transaction")
}

func (s *ServiceSuite) TestCompleteTask_UpdateBalanceError() {
	userID := uuid.New()
	taskID := uuid.New()

	task := &model.Task{
		ID:                    taskID,
		Name:                  "Test Task",
		Reward:                100,
		ReferrerRewardPercent: 10,
		IsActive:              true,
		CreatedAt:             time.Now(),
	}

	user := &model.User{
		ID:        userID,
		Username:  "testuser",
		Email:     "test@example.com",
		Balance:   0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	expectedErr := errors.New("database error")

	s.taskRepo.EXPECT().
		GetByID(s.ctx, taskID).
		Return(task, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userTaskRepoWriter.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, userID, task.Reward).
		Return(expectedErr)

	err := s.service.CompleteTask(s.ctx, userID, taskID)

	s.Error(err)
	s.Contains(err.Error(), "failed to update user balance")
}
