package reader

import (
	"context"
	"errors"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"
)

func (r *repository) GetActive(ctx context.Context) ([]*domainModel.Task, error) {
	query := `SELECT id, name, description, reward, referrer_reward_percent, is_active, created_at
		FROM tasks WHERE is_active = true ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, domainModel.ErrContextCanceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, domainModel.ErrTimeout
		}
		return nil, domainModel.ErrInternal
	}
	defer rows.Close()

	var repoTasks []*repoModel.TaskRow
	for rows.Next() {
		var repoTask repoModel.TaskRow
		err := rows.Scan(
			&repoTask.ID, &repoTask.Name, &repoTask.Description, &repoTask.Reward,
			&repoTask.ReferrerRewardPercent,
			&repoTask.IsActive, &repoTask.CreatedAt,
		)
		if err != nil {
			return nil, domainModel.ErrInternal
		}
		repoTasks = append(repoTasks, &repoTask)
	}

	if err := rows.Err(); err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, domainModel.ErrContextCanceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, domainModel.ErrTimeout
		}
		return nil, domainModel.ErrInternal
	}

	return converter.ToDomainTasks(repoTasks), nil
}
