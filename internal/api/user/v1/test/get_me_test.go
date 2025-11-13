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

func (s *APISuite) TestGetMe_Success() {
	userID := uuid.New()
	user := &model.User{
		ID:           userID,
		Username:     "testuser",
		Email:        "test@example.com",
		Balance:      1000,
		ReferralCode: "REF123",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	s.userService.EXPECT().
		GetBy(mock.Anything, userID).
		Return(user, nil)

	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal(userID.String(), response["id"])
	s.Equal(user.Username, response["username"])
	s.Equal(user.Email, response["email"])
	s.Equal(float64(user.Balance), response["balance"])
	s.Equal(user.ReferralCode, response["referral_code"])
}

func (s *APISuite) TestGetMe_Unauthorized() {
	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusUnauthorized, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Unauthorized", response["error"])
}

func (s *APISuite) TestGetMe_InvalidUserID() {
	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, "invalid-uuid")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Invalid user ID", response["error"])
}

func (s *APISuite) TestGetMe_UserNotFound() {
	userID := uuid.New()

	s.userService.EXPECT().
		GetBy(mock.Anything, userID).
		Return(nil, model.ErrUserNotFound)

	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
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

func (s *APISuite) TestGetMe_ServiceError() {
	userID := uuid.New()

	expectedErr := errors.New("internal error")
	s.userService.EXPECT().
		GetBy(mock.Anything, userID).
		Return(nil, expectedErr)

	req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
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
