package converter

import (
	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"
)

func ToRepoUser(domain *domainModel.User) *repoModel.UserRow {
	if domain == nil {
		return nil
	}
	return &repoModel.UserRow{
		ID:           domain.ID,
		Username:     domain.Username,
		Email:        domain.Email,
		PasswordHash: domain.PasswordHash,
		Balance:      domain.Balance,
		ReferrerID:   domain.ReferrerID,
		ReferralCode: domain.ReferralCode,
		CreatedAt:    domain.CreatedAt,
		UpdatedAt:    domain.UpdatedAt,
	}
}

func ToRepoUsers(domain []*domainModel.User) []*repoModel.UserRow {
	if domain == nil {
		return nil
	}
	repo := make([]*repoModel.UserRow, 0, len(domain))
	for _, d := range domain {
		repo = append(repo, ToRepoUser(d))
	}
	return repo
}

func ToRepoUserSearchField(domain domainModel.UserSearchField) repoModel.UserSearchField {
	return repoModel.UserSearchField(domain)
}
