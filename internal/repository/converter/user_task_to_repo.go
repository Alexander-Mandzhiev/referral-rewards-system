package converter

import (
	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"
)

func ToRepoUserTask(domain *domainModel.UserTask) *repoModel.UserTaskRow {
	if domain == nil {
		return nil
	}
	return &repoModel.UserTaskRow{
		UserID:       domain.UserID,
		TaskID:       domain.TaskID,
		Status:       repoModel.UserTaskStatus(domain.Status),
		CompletedAt:  domain.CompletedAt,
		RewardEarned: domain.RewardEarned,
		CreatedAt:    domain.CreatedAt,
		UpdatedAt:    domain.UpdatedAt,
	}
}

func ToRepoUserTasks(domain []*domainModel.UserTask) []*repoModel.UserTaskRow {
	if domain == nil {
		return nil
	}
	repo := make([]*repoModel.UserTaskRow, 0, len(domain))
	for _, d := range domain {
		repo = append(repo, ToRepoUserTask(d))
	}
	return repo
}
