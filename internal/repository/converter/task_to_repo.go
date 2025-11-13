package converter

import (
	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"
)

func ToRepoTask(domain *domainModel.Task) *repoModel.TaskRow {
	if domain == nil {
		return nil
	}
	return &repoModel.TaskRow{
		ID:                    domain.ID,
		Name:                  domain.Name,
		Description:           domain.Description,
		Reward:                domain.Reward,
		ReferrerRewardPercent: domain.ReferrerRewardPercent,
		IsActive:              domain.IsActive,
		CreatedAt:             domain.CreatedAt,
	}
}

func ToRepoTasks(domain []*domainModel.Task) []*repoModel.TaskRow {
	if domain == nil {
		return nil
	}
	repo := make([]*repoModel.TaskRow, 0, len(domain))
	for _, d := range domain {
		repo = append(repo, ToRepoTask(d))
	}
	return repo
}
