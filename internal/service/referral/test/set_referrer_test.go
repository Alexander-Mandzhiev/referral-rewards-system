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

func (s *ServiceSuite) TestSetReferrer_Success_WithTask() {
	userID := uuid.New()
	referrerID := uuid.New()
	referralCode := "test-referral-code-123456789012"
	taskID := uuid.New()

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		ReferrerID: nil,
		Balance:    0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	referrer := &model.User{
		ID:           referrerID,
		Username:     "referrer",
		Email:        "referrer@example.com",
		ReferralCode: referralCode,
		Balance:      0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	registrationTask := &model.Task{
		ID:                    taskID,
		Name:                  "Регистрация по реферальному коду",
		Description:           stringPtr("Описание"),
		Reward:                50,
		ReferrerRewardPercent: 0,
		IsActive:              true,
		CreatedAt:             time.Now(),
	}

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldReferralCode, referralCode).
		Return(referrer, nil)

	s.userRepoReader.EXPECT().
		CheckIfUserInReferralChain(s.ctx, referrerID, userID).
		Return(false, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userRepoWriter.EXPECT().
		Update(mock.Anything, mock.Anything, mock.MatchedBy(func(u *model.User) bool {
			return u.ID == userID && u.ReferrerID != nil && *u.ReferrerID == referrerID
		})).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.MatchedBy(func(t *model.Transaction) bool {
			return t.UserID == referrerID &&
				t.Type == model.TransactionTypeRegistrationBonus &&
				t.Amount == model.RegistrationBonus &&
				t.RelatedUserID != nil &&
				*t.RelatedUserID == userID
		})).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, referrerID, model.RegistrationBonus).
		Return(nil)

	s.taskRepo.EXPECT().
		GetByName(s.ctx, "Регистрация по реферальному коду").
		Return(registrationTask, nil)

	s.userTaskRepoWriter.EXPECT().
		Create(mock.Anything, mock.Anything, mock.MatchedBy(func(ut *model.UserTask) bool {
			return ut.UserID == userID &&
				ut.TaskID == taskID &&
				ut.Status == model.UserTaskStatusCompleted &&
				ut.RewardEarned == registrationTask.Reward
		})).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.MatchedBy(func(t *model.Transaction) bool {
			return t.UserID == userID &&
				t.Type == model.TransactionTypeTaskCompletion &&
				t.Amount == registrationTask.Reward
		})).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, userID, registrationTask.Reward).
		Return(nil)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.NoError(err)
}

func (s *ServiceSuite) TestSetReferrer_Success_WithTaskAndReferralBonus() {
	userID := uuid.New()
	referrerID := uuid.New()
	referralCode := "test-referral-code-123456789012"
	taskID := uuid.New()

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		ReferrerID: nil,
		Balance:    0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	referrer := &model.User{
		ID:           referrerID,
		Username:     "referrer",
		Email:        "referrer@example.com",
		ReferralCode: referralCode,
		Balance:      0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	registrationTask := &model.Task{
		ID:                    taskID,
		Name:                  "Регистрация по реферальному коду",
		Description:           stringPtr("Описание"),
		Reward:                100,
		ReferrerRewardPercent: 10,
		IsActive:              true,
		CreatedAt:             time.Now(),
	}

	referralReward := (registrationTask.Reward * registrationTask.ReferrerRewardPercent) / 100

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldReferralCode, referralCode).
		Return(referrer, nil)

	s.userRepoReader.EXPECT().
		CheckIfUserInReferralChain(s.ctx, referrerID, userID).
		Return(false, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userRepoWriter.EXPECT().
		Update(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.MatchedBy(func(t *model.Transaction) bool {
			return t.Type == model.TransactionTypeRegistrationBonus
		})).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, referrerID, model.RegistrationBonus).
		Return(nil)

	s.taskRepo.EXPECT().
		GetByName(s.ctx, "Регистрация по реферальному коду").
		Return(registrationTask, nil)

	s.userTaskRepoWriter.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.MatchedBy(func(t *model.Transaction) bool {
			return t.Type == model.TransactionTypeTaskCompletion
		})).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, userID, registrationTask.Reward).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.MatchedBy(func(t *model.Transaction) bool {
			return t.Type == model.TransactionTypeReferralBonus &&
				t.Amount == referralReward &&
				t.UserID == referrerID
		})).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, referrerID, referralReward).
		Return(nil)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.NoError(err)
}

func (s *ServiceSuite) TestSetReferrer_Success_WithoutTask() {
	userID := uuid.New()
	referrerID := uuid.New()
	referralCode := "test-referral-code-123456789012"

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		ReferrerID: nil,
		Balance:    0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	referrer := &model.User{
		ID:           referrerID,
		Username:     "referrer",
		Email:        "referrer@example.com",
		ReferralCode: referralCode,
		Balance:      0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldReferralCode, referralCode).
		Return(referrer, nil)

	s.userRepoReader.EXPECT().
		CheckIfUserInReferralChain(s.ctx, referrerID, userID).
		Return(false, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userRepoWriter.EXPECT().
		Update(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, referrerID, model.RegistrationBonus).
		Return(nil)

	s.taskRepo.EXPECT().
		GetByName(s.ctx, "Регистрация по реферальному коду").
		Return(nil, model.ErrTaskNotFound)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.NoError(err)
}

func (s *ServiceSuite) TestSetReferrer_UserNotFound() {
	userID := uuid.New()
	referralCode := "test-referral-code"

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(nil, model.ErrUserNotFound)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.Error(err)
	s.Contains(err.Error(), "failed to get user")
}

func (s *ServiceSuite) TestSetReferrer_UserAlreadyHasReferrer() {
	userID := uuid.New()
	referrerID := uuid.New()
	referralCode := "test-referral-code"

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		ReferrerID: &referrerID,
		Balance:    0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.Error(err)
	s.Equal(model.ErrUserAlreadyHasReferrer, err)
}

func (s *ServiceSuite) TestSetReferrer_ReferrerNotFound() {
	userID := uuid.New()
	referralCode := "invalid-code"

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		ReferrerID: nil,
		Balance:    0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldReferralCode, referralCode).
		Return(nil, model.ErrUserNotFound)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.Error(err)
	s.Contains(err.Error(), "referrer not found")
}

func (s *ServiceSuite) TestSetReferrer_UserCannotBeOwnReferrer() {
	userID := uuid.New()
	referralCode := "test-referral-code"

	user := &model.User{
		ID:           userID,
		Username:     "testuser",
		Email:        "test@example.com",
		ReferralCode: referralCode,
		ReferrerID:   nil,
		Balance:      0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldReferralCode, referralCode).
		Return(user, nil)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.Error(err)
	s.Equal(model.ErrUserCannotBeOwnReferrer, err)
}

func (s *ServiceSuite) TestSetReferrer_CircularReferralLink() {
	userID := uuid.New()
	referrerID := uuid.New()
	referralCode := "test-referral-code"

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		ReferrerID: nil,
		Balance:    0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	referrer := &model.User{
		ID:           referrerID,
		Username:     "referrer",
		Email:        "referrer@example.com",
		ReferralCode: referralCode,
		Balance:      0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldReferralCode, referralCode).
		Return(referrer, nil)

	s.userRepoReader.EXPECT().
		CheckIfUserInReferralChain(s.ctx, referrerID, userID).
		Return(true, nil)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.Error(err)
	s.Equal(model.ErrCircularReferralLink, err)
}

func (s *ServiceSuite) TestSetReferrer_UpdateUserError() {
	userID := uuid.New()
	referrerID := uuid.New()
	referralCode := "test-referral-code"

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		ReferrerID: nil,
		Balance:    0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	referrer := &model.User{
		ID:           referrerID,
		Username:     "referrer",
		Email:        "referrer@example.com",
		ReferralCode: referralCode,
		Balance:      0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	expectedErr := errors.New("database error")

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldReferralCode, referralCode).
		Return(referrer, nil)

	s.userRepoReader.EXPECT().
		CheckIfUserInReferralChain(s.ctx, referrerID, userID).
		Return(false, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userRepoWriter.EXPECT().
		Update(mock.Anything, mock.Anything, mock.Anything).
		Return(expectedErr)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.Error(err)
	s.Contains(err.Error(), "failed to update user")
}

func (s *ServiceSuite) TestSetReferrer_CreateRegistrationTransactionError() {
	userID := uuid.New()
	referrerID := uuid.New()
	referralCode := "test-referral-code"

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		ReferrerID: nil,
		Balance:    0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	referrer := &model.User{
		ID:           referrerID,
		Username:     "referrer",
		Email:        "referrer@example.com",
		ReferralCode: referralCode,
		Balance:      0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	expectedErr := errors.New("database error")

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldReferralCode, referralCode).
		Return(referrer, nil)

	s.userRepoReader.EXPECT().
		CheckIfUserInReferralChain(s.ctx, referrerID, userID).
		Return(false, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userRepoWriter.EXPECT().
		Update(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(expectedErr)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.Error(err)
	s.Contains(err.Error(), "failed to create registration bonus transaction")
}

func (s *ServiceSuite) TestSetReferrer_UpdateReferrerBalanceError() {
	userID := uuid.New()
	referrerID := uuid.New()
	referralCode := "test-referral-code"

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		ReferrerID: nil,
		Balance:    0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	referrer := &model.User{
		ID:           referrerID,
		Username:     "referrer",
		Email:        "referrer@example.com",
		ReferralCode: referralCode,
		Balance:      0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	expectedErr := errors.New("database error")

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldReferralCode, referralCode).
		Return(referrer, nil)

	s.userRepoReader.EXPECT().
		CheckIfUserInReferralChain(s.ctx, referrerID, userID).
		Return(false, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userRepoWriter.EXPECT().
		Update(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, referrerID, model.RegistrationBonus).
		Return(expectedErr)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.Error(err)
	s.Contains(err.Error(), "failed to update referrer balance")
}

func (s *ServiceSuite) TestSetReferrer_TaskAlreadyExists() {
	userID := uuid.New()
	referrerID := uuid.New()
	referralCode := "test-referral-code"
	taskID := uuid.New()

	user := &model.User{
		ID:         userID,
		Username:   "testuser",
		Email:      "test@example.com",
		ReferrerID: nil,
		Balance:    0,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	referrer := &model.User{
		ID:           referrerID,
		Username:     "referrer",
		Email:        "referrer@example.com",
		ReferralCode: referralCode,
		Balance:      0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	registrationTask := &model.Task{
		ID:                    taskID,
		Name:                  "Регистрация по реферальному коду",
		Description:           stringPtr("Описание"),
		Reward:                50,
		ReferrerRewardPercent: 0,
		IsActive:              true,
		CreatedAt:             time.Now(),
	}

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldID, userID.String()).
		Return(user, nil)

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldReferralCode, referralCode).
		Return(referrer, nil)

	s.userRepoReader.EXPECT().
		CheckIfUserInReferralChain(s.ctx, referrerID, userID).
		Return(false, nil)

	s.txManager.EXPECT().
		WithTx(s.ctx, mock.AnythingOfType("func(context.Context, pgx.Tx) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
			return fn(ctx, nil)
		})

	s.userRepoWriter.EXPECT().
		Update(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.transactionRepo.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(nil)

	s.userRepoWriter.EXPECT().
		UpdateBalance(mock.Anything, mock.Anything, referrerID, model.RegistrationBonus).
		Return(nil)

	s.taskRepo.EXPECT().
		GetByName(s.ctx, "Регистрация по реферальному коду").
		Return(registrationTask, nil)

	s.userTaskRepoWriter.EXPECT().
		Create(mock.Anything, mock.Anything, mock.Anything).
		Return(model.ErrAlreadyExists)

	err := s.service.SetReferrer(s.ctx, userID, referralCode)

	s.NoError(err)
}

func stringPtr(s string) *string {
	return &s
}
