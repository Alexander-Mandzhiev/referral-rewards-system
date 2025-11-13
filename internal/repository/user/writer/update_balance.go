package writer

import (
	"context"
	"errors"
	"time"

	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *repository) UpdateBalance(ctx context.Context, tx pgx.Tx, userID uuid.UUID, amount int) error {
	if tx == nil {
		return domainModel.ErrInternal
	}

	query := `UPDATE users SET balance = balance + $2, updated_at = NOW() WHERE id = $1 RETURNING updated_at`

	var updatedAt time.Time
	err := tx.QueryRow(ctx, query, userID, amount).Scan(&updatedAt)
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
			case repoModel.PgNotNullViolation:
				return domainModel.ErrInvalidInput
			}
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return domainModel.ErrUserNotFound
		}

		return domainModel.ErrInternal
	}

	return nil
}
