package reader

import (
	"context"
	"errors"

	domainModel "referral-rewards-system/internal/model"
	"referral-rewards-system/internal/repository/converter"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/google/uuid"
)

func (r *repository) GetByType(ctx context.Context, userID uuid.UUID, transactionType domainModel.TransactionType) ([]*domainModel.Transaction, error) {
	repoType := repoModel.TransactionType(transactionType)

	query := `SELECT id, user_id, type, amount, description, related_user_id, created_at
		FROM transactions WHERE user_id = $1 AND type = $2 ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, userID, repoType)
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

	var repoTransactions []*repoModel.TransactionRow
	for rows.Next() {
		var repoTransaction repoModel.TransactionRow
		err := rows.Scan(
			&repoTransaction.ID, &repoTransaction.UserID, &repoTransaction.Type, &repoTransaction.Amount,
			&repoTransaction.Description, &repoTransaction.RelatedUserID, &repoTransaction.CreatedAt,
		)
		if err != nil {
			return nil, domainModel.ErrInternal
		}
		repoTransactions = append(repoTransactions, &repoTransaction)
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

	return converter.ToDomainTransactions(repoTransactions), nil
}
