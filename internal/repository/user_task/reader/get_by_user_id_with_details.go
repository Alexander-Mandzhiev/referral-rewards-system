package reader

import (
	"context"
	"errors"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/google/uuid"
)

func (r *repository) GetByUserIDWithDetails(ctx context.Context, userID uuid.UUID) ([]*domainModel.UserTaskWithDetails, error) {
	query := `
		SELECT 
			ut.user_id, ut.task_id, ut.status, ut.completed_at, ut.reward_earned, 
			ut.created_at, ut.updated_at,
			t.id, t.name, t.description, t.reward, t.referrer_reward_percent, 
			t.is_active, t.created_at
		FROM user_tasks ut
		INNER JOIN tasks t ON ut.task_id = t.id
		WHERE ut.user_id = $1
		ORDER BY ut.created_at DESC
	`

	rows, err := r.pool.Query(ctx, query, userID)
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

	var results []*domainModel.UserTaskWithDetails
	for rows.Next() {
		var repoUserTask repoModel.UserTaskRow
		var repoTask repoModel.TaskRow

		err := rows.Scan(
			&repoUserTask.UserID, &repoUserTask.TaskID, &repoUserTask.Status, &repoUserTask.CompletedAt,
			&repoUserTask.RewardEarned, &repoUserTask.CreatedAt, &repoUserTask.UpdatedAt,
			&repoTask.ID, &repoTask.Name, &repoTask.Description, &repoTask.Reward,
			&repoTask.ReferrerRewardPercent, &repoTask.IsActive, &repoTask.CreatedAt,
		)
		if err != nil {
			return nil, domainModel.ErrInternal
		}

		userTask := converter.ToDomainUserTask(&repoUserTask)
		task := converter.ToDomainTask(&repoTask)

		results = append(results, &domainModel.UserTaskWithDetails{
			UserTask: userTask,
			Task:     task,
		})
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

	return results, nil
}
