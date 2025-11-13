package reader

import (
	"context"
	"errors"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/google/uuid"
)

func (r *repository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domainModel.UserSocialLink, error) {
	query := `SELECT user_id, platform, username, verified_at, created_at, updated_at
		FROM user_social_links WHERE user_id = $1 ORDER BY created_at DESC`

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

	var repoLinks []*repoModel.UserSocialLinkRow
	for rows.Next() {
		var repoLink repoModel.UserSocialLinkRow
		err := rows.Scan(
			&repoLink.UserID, &repoLink.Platform, &repoLink.Username, &repoLink.VerifiedAt,
			&repoLink.CreatedAt, &repoLink.UpdatedAt,
		)
		if err != nil {
			return nil, domainModel.ErrInternal
		}
		repoLinks = append(repoLinks, &repoLink)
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

	return converter.ToDomainUserSocialLinks(repoLinks), nil
}
