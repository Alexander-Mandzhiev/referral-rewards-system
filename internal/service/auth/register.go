package auth

import (
	"context"
	"fmt"
	"strings"

	"referral-rewards-system/internal/model"
	"referral-rewards-system/pkg/jwt"
	"referral-rewards-system/pkg/logger"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func (s *authService) Register(ctx context.Context, username, email, password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		logger.Error("Failed to hash password", zap.Error(err))
		return "", fmt.Errorf("failed to hash password: %w", err)
	}

	referralCode := strings.ReplaceAll(uuid.New().String(), "-", "")

	user := &model.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hashedPassword),
		Balance:      0,
		ReferralCode: referralCode,
	}

	if err := s.userRepoWriter.Create(ctx, user); err != nil {
		logger.Error("Failed to create user", zap.Error(err))
		return "", fmt.Errorf("failed to create user: %w", err)
	}

	token, err := jwt.GenerateToken(user.ID.String(), user.Username, s.jwtConfig.SecretKey, s.jwtConfig.TokenExpiry)
	if err != nil {
		logger.Error("Failed to generate token during registration", zap.Error(err))
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return token, nil
}
