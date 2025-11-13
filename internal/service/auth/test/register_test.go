package test

import (
	"context"
	"errors"
	"time"

	"referral-rewards-system/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

func (s *ServiceSuite) TestRegister_Success() {
	username := "testuser"
	email := "test@example.com"
	password := "password123"

	s.userRepoWriter.EXPECT().
		Create(s.ctx, mock.MatchedBy(func(user *model.User) bool {
			return user.Username == username &&
				user.Email == email &&
				user.PasswordHash != "" &&
				user.Balance == 0 &&
				user.ReferralCode != "" &&
				len(user.ReferralCode) == 32
		})).
		RunAndReturn(func(ctx context.Context, user *model.User) error {
			user.ID = uuid.New()
			user.CreatedAt = time.Now()
			user.UpdatedAt = time.Now()
			return nil
		})

	token, err := s.service.Register(s.ctx, username, email, password)

	s.NoError(err)
	s.NotEmpty(token)
}

func (s *ServiceSuite) TestRegister_CreateUserError() {
	expectedErr := errors.New("database error")

	s.userRepoWriter.EXPECT().
		Create(s.ctx, mock.Anything).
		Return(expectedErr)

	token, err := s.service.Register(s.ctx, "testuser", "test@example.com", "password123")

	s.Error(err)
	s.Empty(token)
	s.Contains(err.Error(), "failed to create user")
}

func (s *ServiceSuite) TestRegister_AlreadyExists() {
	s.userRepoWriter.EXPECT().
		Create(s.ctx, mock.Anything).
		Return(model.ErrAlreadyExists)

	token, err := s.service.Register(s.ctx, "testuser", "test@example.com", "password123")

	s.Error(err)
	s.Empty(token)
	s.Contains(err.Error(), "failed to create user")
}
