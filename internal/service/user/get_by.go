package user

import (
	"context"
	"fmt"

	"referral-rewards-system/internal/model"
	"referral-rewards-system/pkg/logger"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userService) GetBy(ctx context.Context, userID uuid.UUID) (*model.User, error) {
	user, err := s.userRepoReader.GetBy(ctx, model.UserSearchFieldID, userID.String())
	if err != nil {
		logger.Error("Failed to get user", zap.Error(err))
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}
