package test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"time"

	"referral-rewards-system/internal/model"
	"referral-rewards-system/pkg/middleware"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

func (s *APISuite) TestGetUserStatus_Success() {
	userID := uuid.New()
	status := &model.UserStatus{
		User: &model.User{
			ID:        userID,
			Username:  "testuser",
			Email:     "test@example.com",
			Balance:   1000,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Tasks:          []*model.UserTaskWithDetails{},
		Transactions:   []*model.Transaction{},
		SocialLinks:    []*model.UserSocialLink{},
		TotalEarned:    1000,
		TotalReferrals: 5,
	}

	s.userService.EXPECT().
		GetUserStatus(mock.Anything, userID, 50, 0).
		Return(status, nil)

	req := httptest.NewRequest(http.MethodGet, "/users/"+userID.String()+"/status", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response model.UserStatus
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.NotNil(response.User)
	s.Equal(userID, response.User.ID)
	s.Equal(status.TotalEarned, response.TotalEarned)
	s.Equal(status.TotalReferrals, response.TotalReferrals)
}

func (s *APISuite) TestGetUserStatus_Success_WithQueryParams() {
	userID := uuid.New()
	status := &model.UserStatus{
		User: &model.User{
			ID:        userID,
			Username:  "testuser",
			Email:     "test@example.com",
			Balance:   1000,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Tasks:          []*model.UserTaskWithDetails{},
		Transactions:   []*model.Transaction{},
		SocialLinks:    []*model.UserSocialLink{},
		TotalEarned:    1000,
		TotalReferrals: 5,
	}

	s.userService.EXPECT().
		GetUserStatus(mock.Anything, userID, 20, 20).
		Return(status, nil)

	req := httptest.NewRequest(http.MethodGet, "/users/"+userID.String()+"/status?limit=20&page=2", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
}

func (s *APISuite) TestGetUserStatus_InvalidUserID() {
	req := httptest.NewRequest(http.MethodGet, "/users/invalid-id/status", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Invalid user ID", response["error"])
}

func (s *APISuite) TestGetUserStatus_Forbidden() {
	userID := uuid.New()
	otherUserID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/users/"+userID.String()+"/status", nil)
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

func (s *APISuite) TestGetUserStatus_InvalidLimit() {
	userID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/users/"+userID.String()+"/status?limit=invalid", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Contains(response["error"], "invalid limit parameter")
}

func (s *APISuite) TestGetUserStatus_InvalidLimit_TooHigh() {
	userID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/users/"+userID.String()+"/status?limit=200", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Contains(response["error"], "invalid limit parameter")
}

func (s *APISuite) TestGetUserStatus_InvalidLimit_Zero() {
	userID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/users/"+userID.String()+"/status?limit=0", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Contains(response["error"], "invalid limit parameter")
}

func (s *APISuite) TestGetUserStatus_InvalidPage() {
	userID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/users/"+userID.String()+"/status?page=invalid", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Contains(response["error"], "invalid page parameter")
}

func (s *APISuite) TestGetUserStatus_InvalidPage_Zero() {
	userID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/users/"+userID.String()+"/status?page=0", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Contains(response["error"], "invalid page parameter")
}

func (s *APISuite) TestGetUserStatus_UserNotFound() {
	userID := uuid.New()

	s.userService.EXPECT().
		GetUserStatus(mock.Anything, userID, 50, 0).
		Return(nil, model.ErrUserNotFound)

	req := httptest.NewRequest(http.MethodGet, "/users/"+userID.String()+"/status", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusNotFound, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("User not found", response["error"])
}

func (s *APISuite) TestGetUserStatus_ServiceError() {
	userID := uuid.New()

	expectedErr := errors.New("internal error")
	s.userService.EXPECT().
		GetUserStatus(mock.Anything, userID, 50, 0).
		Return(nil, expectedErr)

	req := httptest.NewRequest(http.MethodGet, "/users/"+userID.String()+"/status", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusInternalServerError, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Internal server error", response["error"])
}
