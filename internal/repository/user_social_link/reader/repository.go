package reader

import (
	"github.com/jackc/pgx/v5/pgxpool"

	def "referral-rewards-system/internal/repository"
)

var _ def.UserSocialLinkReader = (*repository)(nil)

type repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *repository {
	return &repository{pool: pool}
}
