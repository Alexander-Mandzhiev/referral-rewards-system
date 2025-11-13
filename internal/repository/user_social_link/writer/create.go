package writer

import (
	"context"
	"errors"
	"strings"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/jackc/pgx/v5/pgconn"
)

func (r *repository) Create(ctx context.Context, link *domainModel.UserSocialLink) error {
	repoLink := converter.ToRepoUserSocialLink(link)

	query := `
		INSERT INTO user_social_links (user_id, platform, username, verified_at)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at
	`

	err := r.pool.QueryRow(ctx, query,
		repoLink.UserID, repoLink.Platform, repoLink.Username, repoLink.VerifiedAt,
	).Scan(&link.CreatedAt, &link.UpdatedAt)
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
				if strings.Contains(pgErr.ConstraintName, "platform") && strings.Contains(pgErr.ConstraintName, "username") {
					return domainModel.ErrSocialLinkUsernameAlreadyUsed
				}
				if strings.Contains(pgErr.ConstraintName, "user_id") && strings.Contains(pgErr.ConstraintName, "platform") {
					return domainModel.ErrUserSocialLinkAlreadyExists
				}
				return domainModel.ErrUserSocialLinkAlreadyExists

			case repoModel.PgForeignKeyViolation:
				return domainModel.ErrUserNotFound

			case repoModel.PgNotNullViolation:
				return domainModel.ErrInvalidInput
			}
		}

		return domainModel.ErrInternal
	}

	return nil
}
