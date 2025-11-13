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

func (r *repository) GetByUserAndPlatform(ctx context.Context, userID uuid.UUID, platform string) (*domainModel.UserSocialLink, error) {
	query := `SELECT user_id, platform, username, verified_at, created_at, updated_at
		FROM user_social_links WHERE user_id = $1 AND platform = $2`

	var repoLink repoModel.UserSocialLinkRow
	err := r.pool.QueryRow(ctx, query, userID, platform).Scan(
		&repoLink.UserID, &repoLink.Platform, &repoLink.Username, &repoLink.VerifiedAt,
		&repoLink.CreatedAt, &repoLink.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, domainModel.ErrContextCanceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, domainModel.ErrTimeout
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainModel.ErrUserSocialLinkNotFound
		}

		return nil, domainModel.ErrInternal
	}

	return converter.ToDomainUserSocialLink(&repoLink), nil
}
