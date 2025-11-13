package task

import (
	"context"
	"fmt"

	"referral-rewards-system/internal/model"
	"referral-rewards-system/pkg/logger"

	"go.uber.org/zap"
)

func (s *taskService) GetActive(ctx context.Context) ([]*model.Task, error) {
	tasks, err := s.taskRepo.GetActive(ctx)
	if err != nil {
		logger.Error("Failed to get active tasks", zap.Error(err))
		return nil, fmt.Errorf("failed to get active tasks: %w", err)
	}

	return tasks, nil
}
