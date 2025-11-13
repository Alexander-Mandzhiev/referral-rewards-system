package model

import (
	"time"

	"github.com/google/uuid"
)

type TransactionType string

const (
	TransactionTypeTaskCompletion    TransactionType = "task_completion"
	TransactionTypeReferralBonus     TransactionType = "referral_bonus"
	TransactionTypeRegistrationBonus TransactionType = "registration_bonus"
)

type TransactionRow struct {
	ID            uuid.UUID       `db:"id"`
	UserID        uuid.UUID       `db:"user_id"`
	Type          TransactionType `db:"type"`
	Amount        int             `db:"amount"`
	Description   *string         `db:"description"`
	RelatedUserID *uuid.UUID      `db:"related_user_id"`
	CreatedAt     time.Time       `db:"created_at"`
}
