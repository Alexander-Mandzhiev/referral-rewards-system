package reader

import (
	"context"
	"errors"

	domainModel "referral-rewards-system/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *repository) GetReferralsCount(ctx context.Context, userID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM users WHERE referrer_id = $1`

	var count int
	err := r.pool.QueryRow(ctx, query, userID).Scan(&count)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return 0, domainModel.ErrContextCanceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return 0, domainModel.ErrTimeout
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, domainModel.ErrInternal
	}

	return count, nil
}
