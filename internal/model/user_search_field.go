package model

type UserSearchField string

const (
	UserSearchFieldID           UserSearchField = "id"
	UserSearchFieldUsername     UserSearchField = "username"
	UserSearchFieldEmail        UserSearchField = "email"
	UserSearchFieldReferralCode UserSearchField = "referral_code"
)
