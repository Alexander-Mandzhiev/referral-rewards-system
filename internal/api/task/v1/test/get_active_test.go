package test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"time"

	"referral-rewards-system/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

func (s *APISuite) TestGetActive_Success() {
	tasks := []*model.Task{
		{
			ID:        uuid.New(),
			Name:      "Test Task 1",
			Reward:    100,
			IsActive:  true,
			CreatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			Name:      "Test Task 2",
			Reward:    200,
			IsActive:  true,
			CreatedAt: time.Now(),
		},
	}

	s.taskService.EXPECT().
		GetActive(mock.Anything).
		Return(tasks, nil)

	req := httptest.NewRequest(http.MethodGet, "/tasks/active", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response []*model.Task
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Len(response, 2)
	s.Equal(tasks[0].ID, response[0].ID)
	s.Equal(tasks[1].ID, response[1].ID)
}

func (s *APISuite) TestGetActive_EmptyList() {
	s.taskService.EXPECT().
		GetActive(mock.Anything).
		Return([]*model.Task{}, nil)

	req := httptest.NewRequest(http.MethodGet, "/tasks/active", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response []*model.Task
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Len(response, 0)
}

func (s *APISuite) TestGetActive_ServiceError() {
	expectedErr := errors.New("internal error")
	s.taskService.EXPECT().
		GetActive(mock.Anything).
		Return(nil, expectedErr)

	req := httptest.NewRequest(http.MethodGet, "/tasks/active", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusInternalServerError, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Internal server error", response["error"])
}
