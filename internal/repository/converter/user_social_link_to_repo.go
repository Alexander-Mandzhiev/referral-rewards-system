package converter

import (
	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"
)

func ToRepoUserSocialLink(domain *domainModel.UserSocialLink) *repoModel.UserSocialLinkRow {
	if domain == nil {
		return nil
	}
	return &repoModel.UserSocialLinkRow{
		UserID:     domain.UserID,
		Platform:   domain.Platform,
		Username:   domain.Username,
		VerifiedAt: domain.VerifiedAt,
		CreatedAt:  domain.CreatedAt,
		UpdatedAt:  domain.UpdatedAt,
	}
}

func ToRepoUserSocialLinks(domain []*domainModel.UserSocialLink) []*repoModel.UserSocialLinkRow {
	if domain == nil {
		return nil
	}
	repo := make([]*repoModel.UserSocialLinkRow, 0, len(domain))
	for _, d := range domain {
		repo = append(repo, ToRepoUserSocialLink(d))
	}
	return repo
}
