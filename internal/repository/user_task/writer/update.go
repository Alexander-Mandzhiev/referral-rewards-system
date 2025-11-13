package writer

import (
	"context"
	"errors"
	"time"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *repository) Update(ctx context.Context, tx pgx.Tx, userTask *domainModel.UserTask) error {
	if tx == nil {
		return domainModel.ErrInternal
	}

	repoUserTask := converter.ToRepoUserTask(userTask)

	query := `UPDATE user_tasks
		SET status = $3::user_task_status, 
		    completed_at = CASE WHEN $3::user_task_status = 'completed'::user_task_status AND completed_at IS NULL THEN NOW() ELSE completed_at END,
		    reward_earned = $4, 
		    updated_at = NOW()
		WHERE user_id = $1 AND task_id = $2
		RETURNING updated_at, completed_at`

	var completedAt *time.Time
	err := tx.QueryRow(ctx, query,
		repoUserTask.UserID, repoUserTask.TaskID, repoUserTask.Status,
		repoUserTask.RewardEarned,
	).Scan(&userTask.UpdatedAt, &completedAt)

	if err != nil {
		if errors.Is(err, context.Canceled) {
			return domainModel.ErrContextCanceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return domainModel.ErrTimeout
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case repoModel.PgCheckViolation:
				return domainModel.ErrInvalidInput

			case repoModel.PgNotNullViolation:
				return domainModel.ErrInvalidInput
			}
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return domainModel.ErrNotFound
		}

		return domainModel.ErrInternal
	}

	userTask.CompletedAt = completedAt

	return nil
}
