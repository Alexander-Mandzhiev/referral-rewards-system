package test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"

	"referral-rewards-system/internal/model"
	"referral-rewards-system/pkg/middleware"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

func (s *APISuite) TestCompleteTask_Success() {
	userID := uuid.New()
	taskID := uuid.New()

	reqBody := map[string]string{
		"task_id": taskID.String(),
	}
	body, _ := json.Marshal(reqBody)

	s.taskService.EXPECT().
		CompleteTask(mock.Anything, userID, taskID).
		Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+userID.String()+"/complete", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Task completed successfully", response["message"])
}

func (s *APISuite) TestCompleteTask_InvalidUserID() {
	reqBody := map[string]string{
		"task_id": uuid.New().String(),
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/tasks/invalid-id/complete", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Invalid user ID", response["error"])
}

func (s *APISuite) TestCompleteTask_Forbidden() {
	userID := uuid.New()
	otherUserID := uuid.New()
	taskID := uuid.New()

	reqBody := map[string]string{
		"task_id": taskID.String(),
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+userID.String()+"/complete", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, otherUserID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusForbidden, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Forbidden", response["error"])
}

func (s *APISuite) TestCompleteTask_InvalidRequestBody() {
	userID := uuid.New()

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+userID.String()+"/complete", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Invalid request body", response["error"])
}

func (s *APISuite) TestCompleteTask_ValidationError_EmptyTaskID() {
	userID := uuid.New()

	reqBody := map[string]string{
		"task_id": "",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+userID.String()+"/complete", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("task_id is required", response["error"])
}

func (s *APISuite) TestCompleteTask_InvalidTaskID() {
	userID := uuid.New()

	reqBody := map[string]string{
		"task_id": "invalid-uuid",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+userID.String()+"/complete", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("invalid task_id format", response["error"])
}

func (s *APISuite) TestCompleteTask_InvalidTaskIDFormat() {
	userID := uuid.New()
	taskID := uuid.New()

	reqBody := map[string]string{
		"task_id": taskID.String(),
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+userID.String()+"/complete", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)

	s.taskService.EXPECT().
		CompleteTask(mock.Anything, userID, taskID).
		Return(model.ErrTaskNotFound)

	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusNotFound, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Task not found", response["error"])
}

func (s *APISuite) TestCompleteTask_TaskNotActive() {
	userID := uuid.New()
	taskID := uuid.New()

	reqBody := map[string]string{
		"task_id": taskID.String(),
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+userID.String()+"/complete", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)

	s.taskService.EXPECT().
		CompleteTask(mock.Anything, userID, taskID).
		Return(model.ErrTaskNotActive)

	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Task is not active", response["error"])
}

func (s *APISuite) TestCompleteTask_TaskAlreadyCompleted() {
	userID := uuid.New()
	taskID := uuid.New()

	reqBody := map[string]string{
		"task_id": taskID.String(),
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/tasks/"+userID.String()+"/complete", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)

	s.taskService.EXPECT().
		CompleteTask(mock.Anything, userID, taskID).
		Return(model.ErrTaskAlreadyCompleted)

	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusConflict, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Task already completed", response["error"])
}

func (s *APISuite) TestCompleteTask_ServiceError() {
	userID := uuid.New()
	taskID := uuid.New()

	reqBody := map[string]string{
		"task_id": taskID.String(),
	}
	body, _ := json.Marshal(reqBody)

	expectedErr := errors.New("internal error")
	req := httptest.NewRequest(http.MethodPost, "/tasks/"+userID.String()+"/complete", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)

	s.taskService.EXPECT().
		CompleteTask(mock.Anything, userID, taskID).
		Return(expectedErr)

	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusInternalServerError, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Internal server error", response["error"])
}
