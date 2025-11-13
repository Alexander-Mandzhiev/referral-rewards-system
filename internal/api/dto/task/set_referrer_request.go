package task

import (
	"errors"
	"strings"
)

type SetReferrerRequest struct {
	ReferralCode string `json:"referral_code"`
}

func (r *SetReferrerRequest) Validate() error {
	if strings.TrimSpace(r.ReferralCode) == "" {
		return errors.New("referral_code is required")
	}
	if len(r.ReferralCode) < 3 {
		return errors.New("referral_code must be at least 3 characters")
	}
	if len(r.ReferralCode) > 50 {
		return errors.New("referral_code must be at most 50 characters")
	}
	return nil
}
