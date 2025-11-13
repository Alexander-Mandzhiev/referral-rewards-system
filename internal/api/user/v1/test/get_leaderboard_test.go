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

func (s *APISuite) TestGetLeaderboard_Success() {
	users := []*model.User{
		{
			ID:        uuid.New(),
			Username:  "user1",
			Email:     "user1@example.com",
			Balance:   1000,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        uuid.New(),
			Username:  "user2",
			Email:     "user2@example.com",
			Balance:   500,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	s.userService.EXPECT().
		GetLeaderboard(mock.Anything, 10, 0).
		Return(users, nil)

	req := httptest.NewRequest(http.MethodGet, "/users/leaderboard", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response []*model.User
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Len(response, 2)
	s.Equal(users[0].ID, response[0].ID)
	s.Equal(users[1].ID, response[1].ID)
}

func (s *APISuite) TestGetLeaderboard_Success_WithQueryParams() {
	users := []*model.User{
		{
			ID:        uuid.New(),
			Username:  "user1",
			Email:     "user1@example.com",
			Balance:   1000,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	s.userService.EXPECT().
		GetLeaderboard(mock.Anything, 20, 20).
		Return(users, nil)

	req := httptest.NewRequest(http.MethodGet, "/users/leaderboard?limit=20&page=2", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)
}

func (s *APISuite) TestGetLeaderboard_EmptyList() {
	s.userService.EXPECT().
		GetLeaderboard(mock.Anything, 10, 0).
		Return([]*model.User{}, nil)

	req := httptest.NewRequest(http.MethodGet, "/users/leaderboard", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response []*model.User
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Len(response, 0)
}

func (s *APISuite) TestGetLeaderboard_InvalidLimit() {
	req := httptest.NewRequest(http.MethodGet, "/users/leaderboard?limit=invalid", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Contains(response["error"], "invalid limit parameter")
}

func (s *APISuite) TestGetLeaderboard_InvalidLimit_TooHigh() {
	req := httptest.NewRequest(http.MethodGet, "/users/leaderboard?limit=200", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Contains(response["error"], "invalid limit parameter")
}

func (s *APISuite) TestGetLeaderboard_InvalidLimit_Zero() {
	req := httptest.NewRequest(http.MethodGet, "/users/leaderboard?limit=0", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Contains(response["error"], "invalid limit parameter")
}

func (s *APISuite) TestGetLeaderboard_InvalidPage() {
	req := httptest.NewRequest(http.MethodGet, "/users/leaderboard?page=invalid", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Contains(response["error"], "invalid page parameter")
}

func (s *APISuite) TestGetLeaderboard_InvalidPage_Zero() {
	req := httptest.NewRequest(http.MethodGet, "/users/leaderboard?page=0", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Contains(response["error"], "invalid page parameter")
}

func (s *APISuite) TestGetLeaderboard_ServiceError() {
	expectedErr := errors.New("internal error")
	s.userService.EXPECT().
		GetLeaderboard(mock.Anything, 10, 0).
		Return(nil, expectedErr)

	req := httptest.NewRequest(http.MethodGet, "/users/leaderboard", nil)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusInternalServerError, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Internal server error", response["error"])
}
