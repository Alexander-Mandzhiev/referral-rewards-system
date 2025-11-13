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

func (s *APISuite) TestSetReferrer_Success() {
	userID := uuid.New()
	referralCode := "REF123"

	reqBody := map[string]string{
		"referral_code": referralCode,
	}
	body, _ := json.Marshal(reqBody)

	s.referralService.EXPECT().
		SetReferrer(mock.Anything, userID, referralCode).
		Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusOK, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Referrer set successfully", response["message"])
}

func (s *APISuite) TestSetReferrer_Unauthorized() {
	referralCode := "REF123"

	reqBody := map[string]string{
		"referral_code": referralCode,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusUnauthorized, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Unauthorized", response["error"])
}

func (s *APISuite) TestSetReferrer_InvalidUserID() {
	referralCode := "REF123"

	reqBody := map[string]string{
		"referral_code": referralCode,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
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

func (s *APISuite) TestSetReferrer_InvalidRequestBody() {
	userID := uuid.New()

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBufferString("invalid json"))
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

func (s *APISuite) TestSetReferrer_ValidationError_EmptyReferralCode() {
	userID := uuid.New()

	reqBody := map[string]string{
		"referral_code": "",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("referral_code is required", response["error"])
}

func (s *APISuite) TestSetReferrer_ValidationError_ShortReferralCode() {
	userID := uuid.New()

	reqBody := map[string]string{
		"referral_code": "AB",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("referral_code must be at least 3 characters", response["error"])
}

func (s *APISuite) TestSetReferrer_UserNotFound() {
	userID := uuid.New()
	referralCode := "REF123"

	reqBody := map[string]string{
		"referral_code": referralCode,
	}
	body, _ := json.Marshal(reqBody)

	s.referralService.EXPECT().
		SetReferrer(mock.Anything, userID, referralCode).
		Return(model.ErrUserNotFound)

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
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

func (s *APISuite) TestSetReferrer_ReferrerNotFound() {
	userID := uuid.New()
	referralCode := "INVALID"

	reqBody := map[string]string{
		"referral_code": referralCode,
	}
	body, _ := json.Marshal(reqBody)

	s.referralService.EXPECT().
		SetReferrer(mock.Anything, userID, referralCode).
		Return(model.ErrReferrerNotFound)

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusNotFound, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Referrer not found", response["error"])
}

func (s *APISuite) TestSetReferrer_UserAlreadyHasReferrer() {
	userID := uuid.New()
	referralCode := "REF123"

	reqBody := map[string]string{
		"referral_code": referralCode,
	}
	body, _ := json.Marshal(reqBody)

	s.referralService.EXPECT().
		SetReferrer(mock.Anything, userID, referralCode).
		Return(model.ErrUserAlreadyHasReferrer)

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusConflict, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("User already has a referrer", response["error"])
}

func (s *APISuite) TestSetReferrer_UserCannotBeOwnReferrer() {
	userID := uuid.New()
	referralCode := "REF123"

	reqBody := map[string]string{
		"referral_code": referralCode,
	}
	body, _ := json.Marshal(reqBody)

	s.referralService.EXPECT().
		SetReferrer(mock.Anything, userID, referralCode).
		Return(model.ErrUserCannotBeOwnReferrer)

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("User cannot be their own referrer", response["error"])
}

func (s *APISuite) TestSetReferrer_CircularReferralLink() {
	userID := uuid.New()
	referralCode := "REF123"

	reqBody := map[string]string{
		"referral_code": referralCode,
	}
	body, _ := json.Marshal(reqBody)

	s.referralService.EXPECT().
		SetReferrer(mock.Anything, userID, referralCode).
		Return(model.ErrCircularReferralLink)

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID.String())
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	s.router.ServeHTTP(w, req)

	s.Equal(http.StatusBadRequest, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	s.NoError(err)
	s.Equal("Circular referral link detected", response["error"])
}

func (s *APISuite) TestSetReferrer_ServiceError() {
	userID := uuid.New()
	referralCode := "REF123"

	reqBody := map[string]string{
		"referral_code": referralCode,
	}
	body, _ := json.Marshal(reqBody)

	expectedErr := errors.New("internal error")
	s.referralService.EXPECT().
		SetReferrer(mock.Anything, userID, referralCode).
		Return(expectedErr)

	req := httptest.NewRequest(http.MethodPost, "/users/referrer", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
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
