package converter

import (
	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"
)

func ToDomainTask(repo *repoModel.TaskRow) *domainModel.Task {
	if repo == nil {
		return nil
	}
	return &domainModel.Task{
		ID:                    repo.ID,
		Name:                  repo.Name,
		Description:           repo.Description,
		Reward:                repo.Reward,
		ReferrerRewardPercent: repo.ReferrerRewardPercent,
		IsActive:              repo.IsActive,
		CreatedAt:             repo.CreatedAt,
	}
}

func ToDomainTasks(repo []*repoModel.TaskRow) []*domainModel.Task {
	if repo == nil {
		return nil
	}
	domain := make([]*domainModel.Task, 0, len(repo))
	for _, r := range repo {
		domain = append(domain, ToDomainTask(r))
	}
	return domain
}
