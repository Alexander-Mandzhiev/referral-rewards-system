package model

import (
	"time"

	"github.com/google/uuid"
)

type UserRow struct {
	ID           uuid.UUID  `db:"id"`
	Username     string     `db:"username"`
	Email        string     `db:"email"`
	PasswordHash string     `db:"password_hash"`
	Balance      int        `db:"balance"`
	ReferrerID   *uuid.UUID `db:"referrer_id"`
	ReferralCode string     `db:"referral_code"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"`
}
