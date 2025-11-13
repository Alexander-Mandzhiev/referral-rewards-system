package reader

import (
	"context"
	"errors"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/jackc/pgx/v5"
)

func (r *repository) GetByName(ctx context.Context, name string) (*domainModel.Task, error) {
	query := `SELECT id, name, description, reward, referrer_reward_percent, is_active, created_at
		FROM tasks WHERE name = $1 AND is_active = true`

	var repoTask repoModel.TaskRow
	err := r.pool.QueryRow(ctx, query, name).Scan(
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
