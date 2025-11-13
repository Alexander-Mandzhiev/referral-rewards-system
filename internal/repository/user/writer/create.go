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

func (r *repository) Create(ctx context.Context, user *domainModel.User) error {
	repoUser := converter.ToRepoUser(user)

	query := `INSERT INTO users (username, email, password_hash, balance, referrer_id, referral_code)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query,
		repoUser.Username, repoUser.Email, repoUser.PasswordHash, repoUser.Balance,
		repoUser.ReferrerID, repoUser.ReferralCode,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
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
				if strings.Contains(pgErr.ConstraintName, "username") {
					return domainModel.ErrUsernameAlreadyExists
				}
				if strings.Contains(pgErr.ConstraintName, "email") {
					return domainModel.ErrEmailAlreadyExists
				}
				if strings.Contains(pgErr.ConstraintName, "referral_code") {
					return domainModel.ErrReferralCodeAlreadyExists
				}
				return domainModel.ErrUserAlreadyExists

			case repoModel.PgForeignKeyViolation:
				return domainModel.ErrReferrerNotFound

			case repoModel.PgNotNullViolation:
				return domainModel.ErrInvalidInput
			}
		}

		return domainModel.ErrInternal
	}

	return nil
}
