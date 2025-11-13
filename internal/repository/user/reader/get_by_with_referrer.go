package reader

import (
	"context"
	"errors"
	"time"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *repository) GetByWithReferrer(ctx context.Context, userID uuid.UUID) (*domainModel.User, *domainModel.User, error) {
	query := `
		SELECT 
			u.id, u.username, u.email, u.password_hash, u.balance, u.referrer_id, u.referral_code, u.created_at, u.updated_at,
			r.id, r.username, r.email, r.password_hash, r.balance, r.referrer_id, r.referral_code, r.created_at, r.updated_at
		FROM users u
		LEFT JOIN users r ON u.referrer_id = r.id
		WHERE u.id = $1
	`

	var repoUser repoModel.UserRow
	var repoReferrer repoModel.UserRow

	var referrerID *uuid.UUID
	var referrerUsername, referrerEmail, referrerPasswordHash, referrerReferralCode *string
	var referrerBalance *int
	var referrerReferrerID *uuid.UUID
	var referrerCreatedAt, referrerUpdatedAt *time.Time

	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&repoUser.ID, &repoUser.Username, &repoUser.Email, &repoUser.PasswordHash, &repoUser.Balance,
		&repoUser.ReferrerID, &repoUser.ReferralCode, &repoUser.CreatedAt, &repoUser.UpdatedAt,
		&referrerID, &referrerUsername, &referrerEmail, &referrerPasswordHash, &referrerBalance,
		&referrerReferrerID, &referrerReferralCode, &referrerCreatedAt, &referrerUpdatedAt,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, nil, domainModel.ErrContextCanceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, nil, domainModel.ErrTimeout
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, domainModel.ErrUserNotFound
		}

		return nil, nil, domainModel.ErrInternal
	}

	user := converter.ToDomainUserSafe(&repoUser)

	if referrerID != nil {
		repoReferrer = repoModel.UserRow{
			ID:           *referrerID,
			Username:     *referrerUsername,
			Email:        *referrerEmail,
			PasswordHash: *referrerPasswordHash,
			Balance:      *referrerBalance,
			ReferrerID:   referrerReferrerID,
			ReferralCode: *referrerReferralCode,
		}
		if referrerCreatedAt != nil {
			repoReferrer.CreatedAt = *referrerCreatedAt
		}
		if referrerUpdatedAt != nil {
			repoReferrer.UpdatedAt = *referrerUpdatedAt
		}

		referrer := converter.ToDomainUserSafe(&repoReferrer)
		return user, referrer, nil
	}

	return user, nil, nil
}
