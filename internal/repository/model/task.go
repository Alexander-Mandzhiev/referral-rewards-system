package model

import (
	"time"

	"github.com/google/uuid"
)

type TaskRow struct {
	ID                    uuid.UUID `db:"id"`
	Name                  string    `db:"name"`
	Description           *string   `db:"description"`
	Reward                int       `db:"reward"`
	ReferrerRewardPercent int       `db:"referrer_reward_percent"`
	IsActive              bool      `db:"is_active"`
	CreatedAt             time.Time `db:"created_at"`
}
