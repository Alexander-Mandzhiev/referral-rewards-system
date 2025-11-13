package writer

import (
	"context"
	"errors"
	"strings"
	"time"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *repository) Update(ctx context.Context, tx pgx.Tx, user *domainModel.User) error {
	if tx == nil {
		return domainModel.ErrInternal
	}

	repoUser := converter.ToRepoUser(user)

	query := `UPDATE users
		SET username = $2, email = $3, password_hash = $4, balance = $5, 
		    referrer_id = $6, referral_code = $7, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at`

	var updatedAt time.Time
	err := tx.QueryRow(ctx, query,
		repoUser.ID, repoUser.Username, repoUser.Email, repoUser.PasswordHash,
		repoUser.Balance, repoUser.ReferrerID, repoUser.ReferralCode,
	).Scan(&updatedAt)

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

		if errors.Is(err, pgx.ErrNoRows) {
			return domainModel.ErrUserNotFound
		}

		return domainModel.ErrInternal
	}

	user.UpdatedAt = updatedAt

	return nil
}
