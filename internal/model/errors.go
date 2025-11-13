package model

import "errors"

var (
	ErrNotFound        = errors.New("not found")
	ErrAlreadyExists   = errors.New("already exists")
	ErrInvalidInput    = errors.New("invalid input")
	ErrInternal        = errors.New("internal error")
	ErrContextCanceled = errors.New("context canceled")
	ErrTimeout         = errors.New("timeout")

	ErrUserNotFound              = errors.New("user not found")
	ErrUserAlreadyExists         = errors.New("user already exists")
	ErrUsernameAlreadyExists     = errors.New("username already exists")
	ErrEmailAlreadyExists        = errors.New("email already exists")
	ErrReferralCodeAlreadyExists = errors.New("referral code already exists")
	ErrUserAlreadyHasReferrer    = errors.New("user already has a referrer")
	ErrUserCannotBeOwnReferrer   = errors.New("user cannot be their own referrer")
	ErrInvalidUserID             = errors.New("invalid user id")
	ErrUnsupportedSearchField    = errors.New("unsupported search field")

	ErrTaskNotFound            = errors.New("task not found")
	ErrTaskNotActive           = errors.New("task is not active")
	ErrTaskAlreadyCompleted    = errors.New("task already completed and verified")
	ErrTaskWaitingVerification = errors.New("task already completed, waiting for verification")

	ErrReferrerNotFound     = errors.New("referrer not found")
	ErrCircularReferralLink = errors.New("circular referral link detected")

	ErrUserSocialLinkNotFound        = errors.New("user social link not found")
	ErrUserSocialLinkAlreadyExists   = errors.New("user social link already exists")
	ErrSocialLinkUsernameAlreadyUsed = errors.New("social link username already used on this platform")

	ErrTransactionNotFound = errors.New("transaction not found")
	ErrInvalidAmount       = errors.New("transaction amount must be positive")
)
