package referral

import (
	"context"
	"errors"
	"fmt"

	"referral-rewards-system/internal/model"
	"referral-rewards-system/pkg/logger"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

func (s *referralService) SetReferrer(ctx context.Context, userID uuid.UUID, referralCode string) error {
	user, err := s.userRepoReader.GetBy(ctx, model.UserSearchFieldID, userID.String())
	if err != nil {
		logger.Error("Failed to get user", zap.Error(err))
		return fmt.Errorf("failed to get user: %w", err)
	}

	if user.ReferrerID != nil {
		return model.ErrUserAlreadyHasReferrer
	}

	referrer, err := s.userRepoReader.GetBy(ctx, model.UserSearchFieldReferralCode, referralCode)
	if err != nil {
		if !errors.Is(err, model.ErrUserNotFound) {
			logger.Error("Failed to get referrer", zap.Error(err))
		}
		return fmt.Errorf("referrer not found: %w", err)
	}

	if referrer.ID == userID {
		return model.ErrUserCannotBeOwnReferrer
	}

	isInChain, err := s.userRepoReader.CheckIfUserInReferralChain(ctx, referrer.ID, userID)
	if err != nil {
		logger.Error("Failed to check referral chain", zap.Error(err))
		return fmt.Errorf("failed to check referral chain: %w", err)
	}
	if isInChain {
		return model.ErrCircularReferralLink
	}

	return s.txManager.WithTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		user.ReferrerID = &referrer.ID

		if err := s.userRepoWriter.Update(ctx, tx, user); err != nil {
			logger.Error("Failed to update user", zap.Error(err))
			return fmt.Errorf("failed to update user: %w", err)
		}

		description := fmt.Sprintf("Бонус за регистрацию по реферальному коду пользователя %s", referrer.Username)
		transaction := &model.Transaction{
			UserID:        referrer.ID,
			Type:          model.TransactionTypeRegistrationBonus,
			Amount:        model.RegistrationBonus,
			Description:   &description,
			RelatedUserID: &user.ID,
		}

		if err := s.transactionRepo.Create(ctx, tx, transaction); err != nil {
			logger.Error("Failed to create transaction", zap.Error(err))
			return fmt.Errorf("failed to create registration bonus transaction: %w", err)
		}

		if err := s.userRepoWriter.UpdateBalance(ctx, tx, referrer.ID, model.RegistrationBonus); err != nil {
			logger.Error("Failed to update balance", zap.Error(err))
			return fmt.Errorf("failed to update referrer balance: %w", err)
		}

		registrationTask, err := s.taskRepo.GetByName(ctx, "Регистрация по реферальному коду")
		if err != nil {
			if !errors.Is(err, model.ErrTaskNotFound) {
				logger.Error("Failed to get registration task", zap.Error(err))
				return fmt.Errorf("failed to get registration task: %w", err)
			}
			return nil
		}

		userTask := &model.UserTask{
			UserID:       userID,
			TaskID:       registrationTask.ID,
			Status:       model.UserTaskStatusCompleted,
			RewardEarned: registrationTask.Reward,
		}

		if err := s.userTaskRepoWriter.Create(ctx, tx, userTask); err != nil {
			if !errors.Is(err, model.ErrAlreadyExists) {
				logger.Error("Failed to create user task", zap.Error(err))
				return fmt.Errorf("failed to create user task: %w", err)
			}
			return nil
		}

		taskDescription := fmt.Sprintf("Награда за выполнение задания: %s", registrationTask.Name)
		taskTransaction := &model.Transaction{
			UserID:      userID,
			Type:        model.TransactionTypeTaskCompletion,
			Amount:      registrationTask.Reward,
			Description: &taskDescription,
		}

		if err := s.transactionRepo.Create(ctx, tx, taskTransaction); err != nil {
			logger.Error("Failed to create task transaction", zap.Error(err))
			return fmt.Errorf("failed to create task transaction: %w", err)
		}

		if err := s.userRepoWriter.UpdateBalance(ctx, tx, userID, registrationTask.Reward); err != nil {
			logger.Error("Failed to update user balance", zap.Error(err))
			return fmt.Errorf("failed to update user balance: %w", err)
		}

		if registrationTask.ReferrerRewardPercent > 0 && user.ReferrerID != nil {
			referralReward := (registrationTask.Reward * registrationTask.ReferrerRewardPercent) / 100
			if referralReward > 0 {
				referralDesc := "Реферальный бонус за выполнение задания"
				referralTransaction := &model.Transaction{
					UserID:        *user.ReferrerID,
					Type:          model.TransactionTypeReferralBonus,
					Amount:        referralReward,
					Description:   &referralDesc,
					RelatedUserID: &userID,
				}

				if err := s.transactionRepo.Create(ctx, tx, referralTransaction); err != nil {
					logger.Error("Failed to create referral transaction", zap.Error(err))
					return fmt.Errorf("failed to create referral transaction: %w", err)
				}

				if err := s.userRepoWriter.UpdateBalance(ctx, tx, *user.ReferrerID, referralReward); err != nil {
					logger.Error("Failed to update referrer balance", zap.Error(err))
					return fmt.Errorf("failed to update referrer balance: %w", err)
				}
			}
		}

		return nil
	})
}
