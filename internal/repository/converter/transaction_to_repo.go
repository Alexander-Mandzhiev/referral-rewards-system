package converter

import (
	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"
)

func ToRepoTransaction(domain *domainModel.Transaction) *repoModel.TransactionRow {
	if domain == nil {
		return nil
	}
	return &repoModel.TransactionRow{
		ID:            domain.ID,
		UserID:        domain.UserID,
		Type:          repoModel.TransactionType(domain.Type),
		Amount:        domain.Amount,
		Description:   domain.Description,
		RelatedUserID: domain.RelatedUserID,
		CreatedAt:     domain.CreatedAt,
	}
}

func ToRepoTransactions(domain []*domainModel.Transaction) []*repoModel.TransactionRow {
	if domain == nil {
		return nil
	}
	repo := make([]*repoModel.TransactionRow, 0, len(domain))
	for _, d := range domain {
		repo = append(repo, ToRepoTransaction(d))
	}
	return repo
}
