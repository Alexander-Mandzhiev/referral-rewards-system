package reader

import (
	"context"
	"errors"
	"strings"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *repository) GetByUserAndTask(ctx context.Context, userID, taskID uuid.UUID) (*domainModel.UserTask, error) {
	query := `SELECT user_id, task_id, status, completed_at, reward_earned, created_at, updated_at
		FROM user_tasks WHERE user_id = $1 AND task_id = $2`

	var repoUserTask repoModel.UserTaskRow
	err := r.pool.QueryRow(ctx, query, userID, taskID).Scan(
		&repoUserTask.UserID, &repoUserTask.TaskID, &repoUserTask.Status, &repoUserTask.CompletedAt,
		&repoUserTask.RewardEarned, &repoUserTask.CreatedAt, &repoUserTask.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, domainModel.ErrContextCanceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, domainModel.ErrTimeout
		}

		if errors.Is(err, pgx.ErrNoRows) || err == pgx.ErrNoRows || strings.Contains(err.Error(), "no rows in result set") {
			return nil, domainModel.ErrNotFound
		}

		return nil, domainModel.ErrInternal
	}

	return converter.ToDomainUserTask(&repoUserTask), nil
}
