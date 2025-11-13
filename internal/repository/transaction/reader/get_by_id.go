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

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*domainModel.Transaction, error) {
	query := `SELECT id, user_id, type, amount, description, related_user_id, created_at
		FROM transactions WHERE id = $1`

	var repoTransaction repoModel.TransactionRow
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&repoTransaction.ID, &repoTransaction.UserID, &repoTransaction.Type, &repoTransaction.Amount,
		&repoTransaction.Description, &repoTransaction.RelatedUserID, &repoTransaction.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil, domainModel.ErrContextCanceled
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, domainModel.ErrTimeout
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domainModel.ErrTransactionNotFound
		}

		return nil, domainModel.ErrInternal
	}

	return converter.ToDomainTransaction(&repoTransaction), nil
}
