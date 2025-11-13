package reader

import (
	"context"
	"errors"

	domainModel "referral-rewards-system/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const maxReferralChainDepth = 100

func (r *repository) CheckIfUserInReferralChain(ctx context.Context, targetUserID, userID uuid.UUID) (bool, error) {
	query := `WITH RECURSIVE referral_chain AS (
			-- Начальная точка: целевой пользователь
			SELECT id, referrer_id, 1 as depth
			FROM users
			WHERE id = $1
			
			UNION ALL
			
			-- Рекурсивная часть: идем вверх по цепочке рефереров
			SELECT u.id, u.referrer_id, rc.depth + 1
			FROM users u
			INNER JOIN referral_chain rc ON u.id = rc.referrer_id
			WHERE rc.depth < $3 AND rc.referrer_id IS NOT NULL
		)
		SELECT EXISTS(SELECT 1 FROM referral_chain WHERE id = $2)`

	var exists bool
	err := r.pool.QueryRow(ctx, query, targetUserID, userID, maxReferralChainDepth).Scan(&exists)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return false, domainModel.ErrContextCanceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return false, domainModel.ErrTimeout
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, domainModel.ErrInternal
	}

	return exists, nil
}
