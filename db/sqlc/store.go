package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store interface {
	Querier
	CreateDefaultCategories(ctx context.Context, userID int64) error
	CreateDemoAccount(ctx context.Context, arg CreateDemoAccountParams) (CreateUserRow, error)
	PurgeExpiredDemoAccounts(ctx context.Context, now time.Time) (int64, error)
}

type SQLStore struct {
	connPool *pgxpool.Pool
	*Queries
}

func NewStore(connPool *pgxpool.Pool) Store {
	return &SQLStore{
		connPool: connPool,
		Queries:  New(connPool),
	}
}
