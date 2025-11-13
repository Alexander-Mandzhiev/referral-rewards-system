package reader

import (
	"context"
	"errors"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"
)

func (r *repository) GetLeaderboard(ctx context.Context, limit, offset int) ([]*domainModel.User, error) {
	query := `SELECT id, username, email, balance, referrer_id, referral_code, created_at, updated_at
		FROM users ORDER BY balance DESC LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, query, limit, offset)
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

	var repoUsers []*repoModel.UserRow
	for rows.Next() {
		var repoUser repoModel.UserRow
		err := rows.Scan(
			&repoUser.ID, &repoUser.Username, &repoUser.Email, &repoUser.Balance,
			&repoUser.ReferrerID, &repoUser.ReferralCode, &repoUser.CreatedAt, &repoUser.UpdatedAt,
		)
		if err != nil {
			return nil, domainModel.ErrInternal
		}
		repoUsers = append(repoUsers, &repoUser)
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

	return converter.ToDomainUsers(repoUsers), nil
}
