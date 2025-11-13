package task

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

type CompleteTaskRequest struct {
	TaskID string `json:"task_id"`
}

func (r *CompleteTaskRequest) Validate() error {
	if strings.TrimSpace(r.TaskID) == "" {
		return errors.New("task_id is required")
	}
	if _, err := uuid.Parse(r.TaskID); err != nil {
		return errors.New("invalid task_id format")
	}
	return nil
}
