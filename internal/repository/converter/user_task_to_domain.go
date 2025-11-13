package converter

import (
	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"
)

func ToDomainUserTask(repo *repoModel.UserTaskRow) *domainModel.UserTask {
	if repo == nil {
		return nil
	}
	return &domainModel.UserTask{
		UserID:       repo.UserID,
		TaskID:       repo.TaskID,
		Status:       domainModel.UserTaskStatus(repo.Status),
		CompletedAt:  repo.CompletedAt,
		RewardEarned: repo.RewardEarned,
		CreatedAt:    repo.CreatedAt,
		UpdatedAt:    repo.UpdatedAt,
	}
}

func ToDomainUserTasks(repo []*repoModel.UserTaskRow) []*domainModel.UserTask {
	if repo == nil {
		return nil
	}
	domain := make([]*domainModel.UserTask, 0, len(repo))
	for _, r := range repo {
		domain = append(domain, ToDomainUserTask(r))
	}
	return domain
}
