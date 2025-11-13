package user

import (
	"context"
	"fmt"

	"referral-rewards-system/internal/model"
	"referral-rewards-system/pkg/logger"

	"go.uber.org/zap"
)

func (s *userService) GetLeaderboard(ctx context.Context, limit, offset int) ([]*model.User, error) {
	users, err := s.userRepoReader.GetLeaderboard(ctx, limit, offset)
	if err != nil {
		logger.Error("Failed to get leaderboard", zap.Int("limit", limit), zap.Int("offset", offset), zap.Error(err))
		return nil, fmt.Errorf("failed to get leaderboard: %w", err)
	}

	return users, nil
}
