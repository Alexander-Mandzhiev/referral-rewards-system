package task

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

func (s *taskService) CompleteTask(ctx context.Context, userID, taskID uuid.UUID) error {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		logger.Error("Failed to get task", zap.Error(err))
		return fmt.Errorf("failed to get task: %w", err)
	}

	if !task.IsActive {
		return model.ErrTaskNotActive
	}

	if task.Reward <= 0 {
		return model.ErrInvalidAmount
	}

	user, err := s.userRepoReader.GetBy(ctx, model.UserSearchFieldID, userID.String())
	if err != nil {
		logger.Error("Failed to get user", zap.Error(err))
		return fmt.Errorf("failed to get user: %w", err)
	}

	return s.txManager.WithTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		userTask := &model.UserTask{
			UserID:       userID,
			TaskID:       taskID,
			Status:       model.UserTaskStatusCompleted,
			RewardEarned: task.Reward,
		}

		if err := s.userTaskRepoWriter.Create(ctx, tx, userTask); err != nil {
			if errors.Is(err, model.ErrAlreadyExists) {
				return model.ErrTaskAlreadyCompleted
			}
			logger.Error("Failed to create user task", zap.Error(err))
			return fmt.Errorf("failed to create user task: %w", err)
		}

		description := fmt.Sprintf("Награда за выполнение задания: %s", task.Name)
		transaction := &model.Transaction{
			UserID:      userID,
			Type:        model.TransactionTypeTaskCompletion,
			Amount:      task.Reward,
			Description: &description,
		}

		if err := s.transactionRepo.Create(ctx, tx, transaction); err != nil {
			logger.Error("Failed to create transaction", zap.Error(err))
			return fmt.Errorf("failed to create transaction: %w", err)
		}

		if err := s.userRepoWriter.UpdateBalance(ctx, tx, userID, task.Reward); err != nil {
			logger.Error("Failed to update balance", zap.Error(err))
			return fmt.Errorf("failed to update user balance: %w", err)
		}

		if user.ReferrerID != nil && task.ReferrerRewardPercent > 0 {
			referralReward := (task.Reward * task.ReferrerRewardPercent) / 100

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
