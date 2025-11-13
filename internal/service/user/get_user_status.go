package user

import (
	"context"
	"fmt"

	"referral-rewards-system/internal/model"
	"referral-rewards-system/pkg/logger"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

func (s *userService) GetUserStatus(ctx context.Context, userID uuid.UUID, limit, offset int) (*model.UserStatus, error) {
	g, gCtx := errgroup.WithContext(ctx)

	var user *model.User
	var referrer *model.User
	var tasks []*model.UserTaskWithDetails
	var transactions []*model.Transaction
	var socialLinks []*model.UserSocialLink
	var totalEarned int
	var totalReferrals int

	g.Go(func() error {
		if gCtx.Err() != nil {
			return gCtx.Err()
		}
		var err error
		user, referrer, err = s.userRepoReader.GetByWithReferrer(gCtx, userID)
		if err != nil {
			logger.Error("Failed to get user with referrer", zap.Error(err))
			return fmt.Errorf("failed to get user with referrer: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		if gCtx.Err() != nil {
			return gCtx.Err()
		}
		var err error
		tasks, err = s.userTaskRepo.GetByUserIDWithDetails(gCtx, userID)
		if err != nil {
			logger.Error("Failed to get user tasks", zap.Error(err))
			return fmt.Errorf("failed to get user tasks: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		if gCtx.Err() != nil {
			return gCtx.Err()
		}
		var err error
		transactions, err = s.transactionRepo.GetByUserID(gCtx, userID, limit, offset)
		if err != nil {
			logger.Error("Failed to get transactions", zap.Error(err))
			return fmt.Errorf("failed to get transactions: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		if gCtx.Err() != nil {
			return gCtx.Err()
		}
		var err error
		socialLinks, err = s.socialLinkRepo.GetByUserID(gCtx, userID)
		if err != nil {
			logger.Error("Failed to get social links", zap.Error(err))
			return fmt.Errorf("failed to get social links: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		if gCtx.Err() != nil {
			return gCtx.Err()
		}
		var err error
		totalEarned, err = s.transactionRepo.GetTotalEarned(gCtx, userID)
		if err != nil {
			logger.Error("Failed to get total earned", zap.Error(err))
			return fmt.Errorf("failed to get total earned: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		if gCtx.Err() != nil {
			return gCtx.Err()
		}
		var err error
		totalReferrals, err = s.userRepoReader.GetReferralsCount(gCtx, userID)
		if err != nil {
			logger.Error("Failed to get referrals count", zap.Error(err))
			return fmt.Errorf("failed to get referrals count: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return &model.UserStatus{
		User:           user,
		Tasks:          tasks,
		Transactions:   transactions,
		SocialLinks:    socialLinks,
		Referrer:       referrer,
		TotalEarned:    totalEarned,
		TotalReferrals: totalReferrals,
	}, nil
}
