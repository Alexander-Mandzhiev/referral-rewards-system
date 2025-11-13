package model

import (
	"time"

	"github.com/google/uuid"
)

type UserSocialLink struct {
	UserID     uuid.UUID  `db:"user_id"`
	Platform   string     `db:"platform"`
	Username   string     `db:"username"`
	VerifiedAt *time.Time `db:"verified_at"`
	CreatedAt  time.Time  `db:"created_at"`
	UpdatedAt  time.Time  `db:"updated_at"`
}
