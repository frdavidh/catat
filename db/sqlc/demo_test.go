package db

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/franklindh/catat/util"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

// newDemoParams memakai klien acak dan kapasitas longgar, karena database tes
// bisa berisi akun demo dari run sebelumnya.
func newDemoParams(now time.Time) CreateDemoAccountParams {
	return CreateDemoAccountParams{
		ClientKey:    util.RandomString(32),
		Now:          now,
		ExpiresAt:    now.Add(24 * time.Hour),
		MaxActive:    math.MaxInt64,
		MaxPerClient: 10,
	}
}

func listDemoData(t *testing.T, userID int64) (categories []GetCategoriesByUserRow, transactions []ListTransactionsRow) {
	for _, catType := range []string{"INCOME", "EXPENSE"} {
		rows, err := testStore.GetCategoriesByUser(context.Background(), GetCategoriesByUserParams{UserID: userID, Type: catType})
		require.NoError(t, err)
		categories = append(categories, rows...)
	}

	transactions, err := testStore.ListTransactions(context.Background(), ListTransactionsParams{UserID: userID, Limit: 1000})
	require.NoError(t, err)
	return categories, transactions
}

func TestCreateDemoAccount(t *testing.T) {
	now := time.Now()

	user, err := testStore.CreateDemoAccount(context.Background(), newDemoParams(now))
	require.NoError(t, err)
	require.NotZero(t, user.ID)
	require.Equal(t, "USER", user.Role)
	require.False(t, user.GoogleAuthID.Valid)
	require.Contains(t, user.Email, "@demo.catat.invalid")

	categories, transactions := listDemoData(t, user.ID)
	require.Len(t, categories, len(DefaultCategories))
	require.NotEmpty(t, transactions)

	categoryType := map[int64]string{}
	for _, category := range categories {
		categoryType[category.ID] = category.Type
	}

	oldest := now
	for _, transaction := range transactions {
		require.Equal(t, transaction.Type, categoryType[transaction.CategoryID.Int64])
		require.False(t, transaction.TransactionDate.Time.After(now))
		if transaction.TransactionDate.Time.Before(oldest) {
			oldest = transaction.TransactionDate.Time
		}
	}
	require.WithinDuration(t, now.AddDate(0, 0, -demoHistoryDays), oldest, 48*time.Hour)

	balance, err := testStore.GetTotalBalance(context.Background(), user.ID)
	require.NoError(t, err)
	value, err := balance.Float64Value()
	require.NoError(t, err)
	require.Positive(t, value.Float64)
}

func TestCreateDemoAccountClientLimit(t *testing.T) {
	arg := newDemoParams(time.Now())
	arg.MaxPerClient = 1

	user, err := testStore.CreateDemoAccount(context.Background(), arg)
	require.NoError(t, err)

	_, err = testStore.CreateDemoAccount(context.Background(), arg)
	require.ErrorIs(t, err, ErrDemoClientLimit)

	// Menghapus akun sendiri tidak membuka jatah baru.
	require.NoError(t, testStore.DeleteUser(context.Background(), user.ID))
	_, err = testStore.CreateDemoAccount(context.Background(), arg)
	require.ErrorIs(t, err, ErrDemoClientLimit)

	// Jatah kembali setelah masa berlaku akun lewat.
	later := arg
	later.Now = arg.ExpiresAt.Add(time.Second)
	later.ExpiresAt = later.Now.Add(24 * time.Hour)
	_, err = testStore.CreateDemoAccount(context.Background(), later)
	require.NoError(t, err)
}

func TestCreateDemoAccountEvictsOldestWhenFull(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	// Dibuat hampir 24 jam lalu, jadi ini akun aktif tertua di database tes.
	oldest := newDemoParams(now.Add(-24*time.Hour + time.Minute))
	oldest.MaxPerClient = 1
	first, err := testStore.CreateDemoAccount(ctx, oldest)
	require.NoError(t, err)
	second, err := testStore.CreateDemoAccount(ctx, newDemoParams(now.Add(-23*time.Hour)))
	require.NoError(t, err)

	active, err := testStore.(*SQLStore).CountActiveDemoAccounts(ctx, pgtype.Timestamptz{Time: now, Valid: true})
	require.NoError(t, err)

	arg := newDemoParams(now)
	arg.MaxActive = active
	third, err := testStore.CreateDemoAccount(ctx, arg)
	require.NoError(t, err)

	_, err = testStore.GetUser(ctx, first.ID)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	categories, transactions := listDemoData(t, first.ID)
	require.Empty(t, categories)
	require.Empty(t, transactions)

	for _, id := range []int64{second.ID, third.ID} {
		_, err = testStore.GetUser(ctx, id)
		require.NoError(t, err)
	}

	after, err := testStore.(*SQLStore).CountActiveDemoAccounts(ctx, pgtype.Timestamptz{Time: now, Valid: true})
	require.NoError(t, err)
	require.Equal(t, active, after)

	// Digusur tidak mengembalikan jatah klien.
	again := oldest
	again.Now = now
	_, err = testStore.CreateDemoAccount(ctx, again)
	require.ErrorIs(t, err, ErrDemoClientLimit)
}

func TestCreateDemoAccountEvictsDownToLoweredLimit(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	first, err := testStore.CreateDemoAccount(ctx, newDemoParams(now))
	require.NoError(t, err)

	arg := newDemoParams(now)
	arg.MaxActive = 1
	last, err := testStore.CreateDemoAccount(ctx, arg)
	require.NoError(t, err)

	active, err := testStore.(*SQLStore).CountActiveDemoAccounts(ctx, pgtype.Timestamptz{Time: now, Valid: true})
	require.NoError(t, err)
	require.Equal(t, int64(1), active)

	_, err = testStore.GetUser(ctx, first.ID)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	_, err = testStore.GetUser(ctx, last.ID)
	require.NoError(t, err)
}

func TestCreateDemoAccountConcurrentLimit(t *testing.T) {
	arg := newDemoParams(time.Now())
	arg.MaxPerClient = 2

	const attempts = 6
	errs := make(chan error, attempts)
	var wg sync.WaitGroup
	for range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := testStore.CreateDemoAccount(context.Background(), arg)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)

	succeeded := 0
	for err := range errs {
		if err == nil {
			succeeded++
			continue
		}
		require.True(t, errors.Is(err, ErrDemoClientLimit), "unexpected error: %v", err)
	}
	require.Equal(t, 2, succeeded)
}

func TestPurgeExpiredDemoAccounts(t *testing.T) {
	now := time.Now()
	past := newDemoParams(now.Add(-48 * time.Hour))

	expired, err := testStore.CreateDemoAccount(context.Background(), past)
	require.NoError(t, err)
	selfDeleted, err := testStore.CreateDemoAccount(context.Background(), past)
	require.NoError(t, err)
	require.NoError(t, testStore.DeleteUser(context.Background(), selfDeleted.ID))

	active, err := testStore.CreateDemoAccount(context.Background(), newDemoParams(now))
	require.NoError(t, err)

	regular := createRandomUserTest(t)
	regularCategory := createRandomCategoryTest(t, regular.ID, "EXPENSE")

	deleted, err := testStore.PurgeExpiredDemoAccounts(context.Background(), now)
	require.NoError(t, err)
	require.GreaterOrEqual(t, deleted, int64(1))

	// Akun yang dihapus sendiri juga harus bersih dari kategori yang tertinggal.
	for _, userID := range []int64{expired.ID, selfDeleted.ID} {
		_, err = testStore.GetUser(context.Background(), userID)
		require.ErrorIs(t, err, pgx.ErrNoRows)

		categories, transactions := listDemoData(t, userID)
		require.Empty(t, categories)
		require.Empty(t, transactions)
	}

	categories, transactions := listDemoData(t, active.ID)
	require.Len(t, categories, len(DefaultCategories))
	require.NotEmpty(t, transactions)

	_, err = testStore.GetUser(context.Background(), regular.ID)
	require.NoError(t, err)
	_, err = testStore.GetCategory(context.Background(), regularCategory.ID)
	require.NoError(t, err)

	var records int
	err = testStore.(*SQLStore).connPool.QueryRow(context.Background(),
		"SELECT COUNT(*) FROM demo_accounts WHERE expires_at <= $1", now).Scan(&records)
	require.NoError(t, err)
	require.Zero(t, records)
}

func TestDemoTransactionsNeverInFuture(t *testing.T) {
	// Tepat lewat tengah malam: jam contoh hari ini belum terjadi.
	now := time.Date(2027, time.March, 1, 0, 30, 0, 0, time.UTC)

	samples := demoTransactions(now, time.UTC)
	require.NotEmpty(t, samples)

	known := map[string]string{}
	for _, category := range DefaultCategories {
		known[category.Name] = category.Type
	}
	for _, sample := range samples {
		require.Equal(t, known[sample.Category], sample.Type, sample.Category)
		require.Positive(t, sample.Amount)
		require.False(t, sample.Date.After(now))
		require.True(t, sample.Date.After(now.AddDate(0, 0, -demoHistoryDays-1)))
	}
}

func TestDemoTransactionsUseLocalCalendar(t *testing.T) {
	for _, zone := range []string{"Asia/Jayapura", "Asia/Jakarta"} {
		t.Run(zone, func(t *testing.T) {
			location, err := time.LoadLocation(zone)
			require.NoError(t, err)

			// 00.30 waktu setempat pada tanggal 1: di UTC masih bulan sebelumnya.
			now := time.Date(2027, time.March, 1, 0, 30, 0, 0, location)
			require.Equal(t, time.February, now.UTC().Month())

			today := 0
			for _, sample := range demoTransactions(now, location) {
				require.False(t, sample.Date.After(now))
				local := sample.Date.In(location)
				if local.Month() == time.March {
					// Entri hari ini tetap bertanggal hari ini menurut pengguna.
					require.Equal(t, 1, local.Day())
					today++
					continue
				}
				require.Contains(t, []int{morning, noon, evening}, local.Hour())
			}
			require.Positive(t, today)
		})
	}
}
