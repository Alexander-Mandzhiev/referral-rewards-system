package repository

import (
	"context"

	"referral-rewards-system/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type UserReader interface {
	GetBy(ctx context.Context, field model.UserSearchField, value string) (*model.User, error)
	GetByWithReferrer(ctx context.Context, userID uuid.UUID) (*model.User, *model.User, error)
	GetLeaderboard(ctx context.Context, limit, offset int) ([]*model.User, error)
	CheckIfUserInReferralChain(ctx context.Context, targetUserID, userID uuid.UUID) (bool, error)
	GetReferralsCount(ctx context.Context, userID uuid.UUID) (int, error)
}

type UserWriter interface {
	Create(ctx context.Context, user *model.User) error
	Update(ctx context.Context, tx pgx.Tx, user *model.User) error
	UpdateBalance(ctx context.Context, tx pgx.Tx, userID uuid.UUID, amount int) error
}

type TaskReader interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.Task, error)
	GetAll(ctx context.Context) ([]*model.Task, error)
	GetActive(ctx context.Context) ([]*model.Task, error)
	GetByName(ctx context.Context, name string) (*model.Task, error)
}

type UserTaskReader interface {
	GetByUserAndTask(ctx context.Context, userID, taskID uuid.UUID) (*model.UserTask, error)
	GetByUserIDWithDetails(ctx context.Context, userID uuid.UUID) ([]*model.UserTaskWithDetails, error)
}

type UserTaskWriter interface {
	Create(ctx context.Context, tx pgx.Tx, userTask *model.UserTask) error
	Update(ctx context.Context, tx pgx.Tx, userTask *model.UserTask) error
}

type TransactionReader interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.Transaction, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*model.Transaction, error)
	GetByType(ctx context.Context, userID uuid.UUID, transactionType model.TransactionType) ([]*model.Transaction, error)
	GetTotalEarned(ctx context.Context, userID uuid.UUID) (int, error)
}

type TransactionWriter interface {
	Create(ctx context.Context, tx pgx.Tx, transaction *model.Transaction) error
}

type UserSocialLinkReader interface {
	GetByUserAndPlatform(ctx context.Context, userID uuid.UUID, platform string) (*model.UserSocialLink, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*model.UserSocialLink, error)
	GetByPlatformAndUsername(ctx context.Context, platform, username string) (*model.UserSocialLink, error)
}

type UserSocialLinkWriter interface {
	Create(ctx context.Context, link *model.UserSocialLink) error
	UpdateVerifiedAt(ctx context.Context, userID uuid.UUID, platform string) error
}

type TxManager interface {
	WithTx(ctx context.Context, fn func(context.Context, pgx.Tx) error) error
}
