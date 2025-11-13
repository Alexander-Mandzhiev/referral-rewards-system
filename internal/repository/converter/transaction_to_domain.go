package converter

import (
	domainModel "referral-rewards-system/internal/model"
	repoModel "referral-rewards-system/internal/repository/model"
)

func ToDomainTransaction(repo *repoModel.TransactionRow) *domainModel.Transaction {
	if repo == nil {
		return nil
	}
	return &domainModel.Transaction{
		ID:            repo.ID,
		UserID:        repo.UserID,
		Type:          domainModel.TransactionType(repo.Type),
		Amount:        repo.Amount,
		Description:   repo.Description,
		RelatedUserID: repo.RelatedUserID,
		CreatedAt:     repo.CreatedAt,
	}
}

func ToDomainTransactions(repo []*repoModel.TransactionRow) []*domainModel.Transaction {
	if repo == nil {
		return nil
	}
	domain := make([]*domainModel.Transaction, 0, len(repo))
	for _, r := range repo {
		domain = append(domain, ToDomainTransaction(r))
	}
	return domain
}
