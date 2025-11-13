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

func (r *repository) Create(ctx context.Context, tx pgx.Tx, userTask *domainModel.UserTask) error {
	if tx == nil {
		return domainModel.ErrInternal
	}

	repoUserTask := converter.ToRepoUserTask(userTask)

	query := `INSERT INTO user_tasks (user_id, task_id, status, completed_at, reward_earned)
		VALUES ($1, $2, $3::user_task_status, CASE WHEN $3::user_task_status = 'completed'::user_task_status THEN NOW() ELSE NULL END, $4)
		RETURNING created_at, updated_at, completed_at`

	var completedAt *time.Time
	err := tx.QueryRow(ctx, query,
		repoUserTask.UserID, repoUserTask.TaskID, repoUserTask.Status,
		repoUserTask.RewardEarned,
	).Scan(&userTask.CreatedAt, &userTask.UpdatedAt, &completedAt)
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
			case repoModel.PgUniqueViolation:
				return domainModel.ErrAlreadyExists

			case repoModel.PgForeignKeyViolation:
				if pgErr.ConstraintName == "user_tasks_user_id_fkey" {
					return domainModel.ErrUserNotFound
				}
				if pgErr.ConstraintName == "user_tasks_task_id_fkey" {
					return domainModel.ErrTaskNotFound
				}
				return domainModel.ErrInvalidInput

			case repoModel.PgCheckViolation:
				return domainModel.ErrInvalidInput

			case repoModel.PgNotNullViolation:
				return domainModel.ErrInvalidInput
			}
		}

		return domainModel.ErrInternal
	}

	userTask.CompletedAt = completedAt

	return nil
}
