package db

import (
	"context"
	"errors"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/franklindh/catat/util"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

func quotaTransaction(userID int64) CreateTransactionParams {
	return CreateTransactionParams{
		UserID:          userID,
		Amount:          pgtype.Numeric{Int: big.NewInt(1000), Valid: true},
		TransactionDate: pgtype.Timestamptz{Time: time.Now(), Valid: true},
		Type:            "EXPENSE",
	}
}

func requireQuotaError(t *testing.T, err error, limit int64, demo bool) {
	var quotaErr *QuotaError
	require.ErrorAs(t, err, &quotaErr)
	require.Equal(t, limit, quotaErr.Limit)
	require.Equal(t, demo, quotaErr.Demo)
}

func TestTransactionQuota(t *testing.T) {
	ctx := context.Background()
	user := createRandomUserTest(t)
	quota := Quota{Regular: 2, Demo: 1}

	first, err := testStore.CreateTransactionWithinQuota(ctx, quotaTransaction(user.ID), quota)
	require.NoError(t, err)
	_, err = testStore.CreateTransactionWithinQuota(ctx, quotaTransaction(user.ID), quota)
	require.NoError(t, err)
	_, err = testStore.CreateTransactionWithinQuota(ctx, quotaTransaction(user.ID), quota)
	requireQuotaError(t, err, 2, false)

	// Menghapus tidak mengembalikan jatah: barisnya masih tersimpan.
	require.NoError(t, testStore.DeleteTransaction(ctx, DeleteTransactionParams{ID: first.ID, UserID: user.ID}))
	_, err = testStore.CreateTransactionWithinQuota(ctx, quotaTransaction(user.ID), quota)
	requireQuotaError(t, err, 2, false)

	used, err := testStore.CountTransactionRows(ctx, user.ID)
	require.NoError(t, err)
	require.Equal(t, int64(2), used)
}

func TestCategoryQuota(t *testing.T) {
	ctx := context.Background()
	user := createRandomUserTest(t)
	quota := Quota{Regular: 1}
	category := func() CreateCategoryParams {
		return CreateCategoryParams{UserID: user.ID, Name: util.RandomString(12), Type: "EXPENSE"}
	}

	first, err := testStore.CreateCategoryWithinQuota(ctx, category(), quota)
	require.NoError(t, err)
	require.NoError(t, testStore.DeleteCategory(ctx, DeleteCategoryParams{ID: first.ID, UserID: user.ID}))
	_, err = testStore.CreateCategoryWithinQuota(ctx, category(), quota)
	requireQuotaError(t, err, 1, false)
}

func TestDemoAccountGetsDemoQuota(t *testing.T) {
	ctx := context.Background()
	user, err := testStore.CreateDemoAccount(ctx, newDemoParams(time.Now()))
	require.NoError(t, err)

	demo, err := testStore.IsDemoUser(ctx, user.ID)
	require.NoError(t, err)
	require.True(t, demo)

	seeded, err := testStore.CountTransactionRows(ctx, user.ID)
	require.NoError(t, err)
	quota := Quota{Regular: 100000, Demo: seeded + 1}

	_, err = testStore.CreateTransactionWithinQuota(ctx, quotaTransaction(user.ID), quota)
	require.NoError(t, err)
	_, err = testStore.CreateTransactionWithinQuota(ctx, quotaTransaction(user.ID), quota)
	requireQuotaError(t, err, seeded+1, true)
}

func TestQuotaHoldsUnderConcurrency(t *testing.T) {
	ctx := context.Background()
	user := createRandomUserTest(t)
	quota := Quota{Regular: 3}

	const attempts = 12
	errs := make(chan error, attempts)
	var wg sync.WaitGroup
	for range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := testStore.CreateTransactionWithinQuota(ctx, quotaTransaction(user.ID), quota)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)

	succeeded := 0
	for err := range errs {
		var quotaErr *QuotaError
		if err == nil {
			succeeded++
			continue
		}
		require.True(t, errors.As(err, &quotaErr), "unexpected error: %v", err)
	}
	require.Equal(t, 3, succeeded)
}

func TestQuotaRejectsDeletedUser(t *testing.T) {
	ctx := context.Background()
	user := createRandomUserTest(t)
	require.NoError(t, testStore.DeleteUser(ctx, user.ID))

	exists, err := testStore.UserExists(ctx, user.ID)
	require.NoError(t, err)
	require.False(t, exists)

	quota := Quota{Regular: 10}
	_, err = testStore.CreateTransactionWithinQuota(ctx, quotaTransaction(user.ID), quota)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	// Tanpa foreign key, kategori yatim hanya dicegah oleh pengecekan ini.
	_, err = testStore.CreateCategoryWithinQuota(ctx, CreateCategoryParams{UserID: user.ID, Name: "a", Type: "EXPENSE"}, quota)
	require.ErrorIs(t, err, pgx.ErrNoRows)
}
