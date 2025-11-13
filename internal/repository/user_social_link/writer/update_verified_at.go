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

func (r *repository) UpdateVerifiedAt(ctx context.Context, userID uuid.UUID, platform string) error {
	query := `UPDATE user_social_links SET verified_at = NOW(), updated_at = NOW()
		WHERE user_id = $1 AND platform = $2 RETURNING updated_at`

	var updatedAt time.Time
	err := r.pool.QueryRow(ctx, query, userID, platform).Scan(&updatedAt)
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
			return domainModel.ErrUserSocialLinkNotFound
		}

		return domainModel.ErrInternal
	}

	return nil
}
