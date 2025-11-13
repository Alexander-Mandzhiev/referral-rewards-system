package converter

import (
	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"
)

func ToDomainUserSocialLink(repo *repoModel.UserSocialLinkRow) *domainModel.UserSocialLink {
	if repo == nil {
		return nil
	}
	return &domainModel.UserSocialLink{
		UserID:     repo.UserID,
		Platform:   repo.Platform,
		Username:   repo.Username,
		VerifiedAt: repo.VerifiedAt,
		CreatedAt:  repo.CreatedAt,
		UpdatedAt:  repo.UpdatedAt,
	}
}

func ToDomainUserSocialLinks(repo []*repoModel.UserSocialLinkRow) []*domainModel.UserSocialLink {
	if repo == nil {
		return nil
	}
	domain := make([]*domainModel.UserSocialLink, 0, len(repo))
	for _, r := range repo {
		domain = append(domain, ToDomainUserSocialLink(r))
	}
	return domain
}
