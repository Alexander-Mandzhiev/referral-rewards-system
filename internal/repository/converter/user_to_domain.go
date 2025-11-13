package converter

import (
	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"
)

func ToDomainUser(repo *repoModel.UserRow) *domainModel.User {
	if repo == nil {
		return nil
	}
	return &domainModel.User{
		ID:           repo.ID,
		Username:     repo.Username,
		Email:        repo.Email,
		PasswordHash: repo.PasswordHash,
		Balance:      repo.Balance,
		ReferrerID:   repo.ReferrerID,
		ReferralCode: repo.ReferralCode,
		CreatedAt:    repo.CreatedAt,
		UpdatedAt:    repo.UpdatedAt,
	}
}

func ToDomainUserSafe(repo *repoModel.UserRow) *domainModel.User {
	if repo == nil {
		return nil
	}
	user := ToDomainUser(repo)
	user.PasswordHash = ""
	return user
}

func ToDomainUsers(repo []*repoModel.UserRow) []*domainModel.User {
	if repo == nil {
		return nil
	}
	domain := make([]*domainModel.User, 0, len(repo))
	for _, r := range repo {
		domain = append(domain, ToDomainUserSafe(r))
	}
	return domain
}

func ToDomainUserSearchField(repo repoModel.UserSearchField) domainModel.UserSearchField {
	return domainModel.UserSearchField(repo)
}
