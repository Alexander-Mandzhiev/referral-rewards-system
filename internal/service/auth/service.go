package auth

import (
	"referral-rewards-system/internal/config"
	"referral-rewards-system/internal/repository"
	"referral-rewards-system/internal/service"
)

type authService struct {
	userRepoReader repository.UserReader
	userRepoWriter repository.UserWriter
	jwtConfig      config.JWTConfig
}

func NewService(
	userRepoReader repository.UserReader,
	userRepoWriter repository.UserWriter,
	jwtConfig config.JWTConfig,
) service.AuthService {
	return &authService{
		userRepoReader: userRepoReader,
		userRepoWriter: userRepoWriter,
		jwtConfig:      jwtConfig,
	}
}
