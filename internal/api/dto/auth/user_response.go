package auth

type UserResponse struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	Balance      int    `json:"balance"`
	ReferralCode string `json:"referral_code"`
}
