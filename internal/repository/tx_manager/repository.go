package tx_manager

import (
	def "referral-rewards-system/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ def.TxManager = (*repository)(nil)

type repository struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) *repository {
	return &repository{
		pool: pool,
	}
}
