package writer

import (
	"context"
	"errors"

	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *repository) Create(ctx context.Context, tx pgx.Tx, transaction *domainModel.Transaction) error {
	if tx == nil {
		return domainModel.ErrInternal
	}

	query := `INSERT INTO transactions (user_id, type, amount, description, related_user_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`

	err := tx.QueryRow(ctx, query, transaction.UserID, transaction.Type, transaction.Amount,
		transaction.Description, transaction.RelatedUserID,
	).Scan(&transaction.ID, &transaction.CreatedAt)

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
