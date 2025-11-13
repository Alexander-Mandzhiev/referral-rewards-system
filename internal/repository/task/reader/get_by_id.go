package reader

import (
	"context"
	"errors"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*domainModel.Task, error) {
	query := `SELECT id, name, description, reward, referrer_reward_percent, is_active, created_at
		FROM tasks WHERE id = $1`

	var repoTask repoModel.TaskRow
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&repoTask.ID, &repoTask.Name, &repoTask.Description, &repoTask.Reward,
		&repoTask.ReferrerRewardPercent,
		&repoTask.IsActive, &repoTask.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, domainModel.ErrContextCanceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, domainModel.ErrTimeout
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainModel.ErrTaskNotFound
		}

		return nil, domainModel.ErrInternal
	}

	return converter.ToDomainTask(&repoTask), nil
}
