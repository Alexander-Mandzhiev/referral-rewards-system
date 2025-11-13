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

func (r *repository) GetBy(ctx context.Context, field domainModel.UserSearchField, value string) (*domainModel.User, error) {
	const queryBase = `SELECT id, username, email, password_hash, balance, referrer_id, referral_code, created_at, updated_at FROM users`

	var queryTail string
	var queryValue interface{}

	repoField := converter.ToRepoUserSearchField(field)
	switch repoField {
	case repoModel.UserSearchFieldID:
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, domainModel.ErrInvalidUserID
		}
		queryTail = `WHERE id = $1`
		queryValue = id
	case repoModel.UserSearchFieldUsername:
		queryTail = `WHERE username = $1`
		queryValue = value
	case repoModel.UserSearchFieldEmail:
		queryTail = `WHERE email = $1`
		queryValue = value
	case repoModel.UserSearchFieldReferralCode:
		queryTail = `WHERE referral_code = $1`
		queryValue = value
	default:
		return nil, domainModel.ErrUnsupportedSearchField
	}

	query := queryBase + " " + queryTail

	var repoUser repoModel.UserRow
	err := r.pool.QueryRow(ctx, query, queryValue).Scan(
		&repoUser.ID, &repoUser.Username, &repoUser.Email, &repoUser.PasswordHash, &repoUser.Balance,
		&repoUser.ReferrerID, &repoUser.ReferralCode, &repoUser.CreatedAt, &repoUser.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, domainModel.ErrContextCanceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, domainModel.ErrTimeout
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainModel.ErrUserNotFound
		}

		return nil, domainModel.ErrInternal
	}

	return converter.ToDomainUser(&repoUser), nil
}
