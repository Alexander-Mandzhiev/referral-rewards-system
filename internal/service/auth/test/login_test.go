package test

import (
	"errors"
	"time"

	"referral-rewards-system/internal/model"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (s *ServiceSuite) TestLogin_Success() {
	username := "testuser"
	password := "password123"

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	s.Require().NoError(err)

	user := &model.User{
		ID:           uuid.New(),
		Username:     username,
		Email:        "test@example.com",
		PasswordHash: string(hashedPassword),
		Balance:      0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldUsername, username).
		Return(user, nil)

	token, err := s.service.Login(s.ctx, username, password)

	s.NoError(err)
	s.NotEmpty(token)
}

func (s *ServiceSuite) TestLogin_UserNotFound() {
	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldUsername, "testuser").
		Return(nil, model.ErrUserNotFound)

	token, err := s.service.Login(s.ctx, "testuser", "password123")

	s.Error(err)
	s.Empty(token)
	s.Contains(err.Error(), "invalid credentials")
}

func (s *ServiceSuite) TestLogin_InvalidPassword() {
	username := "testuser"

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	s.Require().NoError(err)

	user := &model.User{
		ID:           uuid.New(),
		Username:     username,
		Email:        "test@example.com",
		PasswordHash: string(hashedPassword),
		Balance:      0,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldUsername, username).
		Return(user, nil)

	token, err := s.service.Login(s.ctx, username, "wrongpassword")

	s.Error(err)
	s.Empty(token)
	s.Contains(err.Error(), "invalid credentials")
}

func (s *ServiceSuite) TestLogin_GetUserError() {
	expectedErr := errors.New("database error")

	s.userRepoReader.EXPECT().
		GetBy(s.ctx, model.UserSearchFieldUsername, "testuser").
		Return(nil, expectedErr)

	token, err := s.service.Login(s.ctx, "testuser", "password123")

	s.Error(err)
	s.Empty(token)
	s.Contains(err.Error(), "failed to get user")
}
