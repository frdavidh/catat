package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Quota adalah batas jumlah baris per akun.
type Quota struct {
	Regular int64
	Demo    int64
}

// For mengembalikan batas yang berlaku untuk jenis akun.
func (q Quota) For(demo bool) int64 {
	if demo {
		return q.Demo
	}
	return q.Regular
}

// QuotaError: akun sudah mencapai batasnya.
type QuotaError struct {
	Limit int64
	Demo  bool
}

func (e *QuotaError) Error() string {
	return fmt.Sprintf("account quota of %d reached", e.Limit)
}

// withinQuota menjalankan insert dalam satu transaksi bersama pengecekan kuota.
// Baris user dikunci dulu, sehingga request bersamaan tidak bisa melewati batas.
// User yang sudah tidak ada menghasilkan pgx.ErrNoRows.
func (store *SQLStore) withinQuota(
	ctx context.Context,
	userID int64,
	quota Quota,
	count func(*Queries) (int64, error),
	insert func(*Queries) error,
) error {
	return pgx.BeginFunc(ctx, store.connPool, func(tx pgx.Tx) error {
		q := store.Queries.WithTx(tx)

		if _, err := q.LockUser(ctx, userID); err != nil {
			return fmt.Errorf("lock user: %w", err)
		}
		demo, err := q.IsDemoUser(ctx, userID)
		if err != nil {
			return fmt.Errorf("check demo user: %w", err)
		}
		used, err := count(q)
		if err != nil {
			return fmt.Errorf("count rows: %w", err)
		}
		if limit := quota.For(demo); used >= limit {
			return &QuotaError{Limit: limit, Demo: demo}
		}

		return insert(q)
	})
}

// CreateTransactionWithinQuota membuat transaksi bila kuota akun masih ada.
func (store *SQLStore) CreateTransactionWithinQuota(ctx context.Context, arg CreateTransactionParams, quota Quota) (CreateTransactionRow, error) {
	var row CreateTransactionRow
	err := store.withinQuota(ctx, arg.UserID, quota,
		func(q *Queries) (int64, error) { return q.CountTransactionRows(ctx, arg.UserID) },
		func(q *Queries) (err error) {
			row, err = q.CreateTransaction(ctx, arg)
			return err
		})
	if err != nil {
		return CreateTransactionRow{}, err
	}
	return row, nil
}

// CreateCategoryWithinQuota membuat kategori bila kuota akun masih ada.
func (store *SQLStore) CreateCategoryWithinQuota(ctx context.Context, arg CreateCategoryParams, quota Quota) (CreateCategoryRow, error) {
	var row CreateCategoryRow
	err := store.withinQuota(ctx, arg.UserID, quota,
		func(q *Queries) (int64, error) { return q.CountCategoryRows(ctx, arg.UserID) },
		func(q *Queries) (err error) {
			row, err = q.CreateCategory(ctx, arg)
			return err
		})
	if err != nil {
		return CreateCategoryRow{}, err
	}
	return row, nil
}
