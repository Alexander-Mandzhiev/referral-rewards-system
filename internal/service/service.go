package service

import (
	"context"
	"referral-rewards-system/internal/model"

	"github.com/google/uuid"
)

type UserService interface {
	GetBy(ctx context.Context, userID uuid.UUID) (*model.User, error)
	GetUserStatus(ctx context.Context, userID uuid.UUID, limit, offset int) (*model.UserStatus, error)
	GetLeaderboard(ctx context.Context, limit, offset int) ([]*model.User, error)
}

type TaskService interface {
	GetActive(ctx context.Context) ([]*model.Task, error)
	CompleteTask(ctx context.Context, userID, taskID uuid.UUID) error
}

type ReferralService interface {
	SetReferrer(ctx context.Context, userID uuid.UUID, referralCode string) error
}

type AuthService interface {
	Register(ctx context.Context, username, email, password string) (string, error)
	Login(ctx context.Context, username, password string) (string, error)
}
