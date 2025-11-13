package auth

import (
	"context"
	"errors"
	"fmt"

	"referral-rewards-system/internal/model"
	"referral-rewards-system/pkg/jwt"
	"referral-rewards-system/pkg/logger"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func (s *authService) Login(ctx context.Context, username, password string) (string, error) {
	user, err := s.userRepoReader.GetBy(ctx, model.UserSearchFieldUsername, username)
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			return "", fmt.Errorf("invalid credentials")
		}
		logger.Error("Failed to get user for login", zap.Error(err))
		return "", fmt.Errorf("failed to get user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", fmt.Errorf("invalid credentials")
	}

	token, err := jwt.GenerateToken(user.ID.String(), user.Username, s.jwtConfig.SecretKey, s.jwtConfig.TokenExpiry)
	if err != nil {
		logger.Error("Failed to generate token", zap.Error(err))
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return token, nil
}
