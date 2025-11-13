package model

import (
	"time"

	"github.com/google/uuid"
)

type UserTaskStatus string

const (
	UserTaskStatusPending   UserTaskStatus = "pending"
	UserTaskStatusCompleted UserTaskStatus = "completed"
	UserTaskStatusVerified  UserTaskStatus = "verified"
)

type UserTaskRow struct {
	UserID       uuid.UUID      `db:"user_id"`
	TaskID       uuid.UUID      `db:"task_id"`
	Status       UserTaskStatus `db:"status"`
	CompletedAt  *time.Time     `db:"completed_at"`
	RewardEarned int            `db:"reward_earned"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
}
