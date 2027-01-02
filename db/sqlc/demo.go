package db

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ErrDemoClientLimit: satu klien sudah mencapai batas akun demo.
var ErrDemoClientLimit = errors.New("demo account limit reached for this client")

type CreateDemoAccountParams struct {
	// ClientKey adalah identitas klien yang sudah di-hash, bukan IP mentah.
	ClientKey string
	// Location menentukan tanggal dan jam data contoh. Nil berarti UTC.
	Location     *time.Location
	Now          time.Time
	ExpiresAt    time.Time
	MaxActive    int64
	MaxPerClient int64
}

// CreateDemoAccount membuat user sementara beserta kategori default dan transaksi
// contoh dalam satu transaksi database.
func (store *SQLStore) CreateDemoAccount(ctx context.Context, arg CreateDemoAccountParams) (CreateUserRow, error) {
	var user CreateUserRow
	now := pgtype.Timestamptz{Time: arg.Now, Valid: true}

	err := pgx.BeginFunc(ctx, store.connPool, func(tx pgx.Tx) error {
		q := store.Queries.WithTx(tx)

		if err := q.LockDemoAccounts(ctx); err != nil {
			return fmt.Errorf("lock demo accounts: %w", err)
		}

		perClient, err := q.CountDemoAccountsByClient(ctx, CountDemoAccountsByClientParams{
			ClientKey: arg.ClientKey,
			Now:       now,
		})
		if err != nil {
			return fmt.Errorf("count demo accounts by client: %w", err)
		}
		if perClient >= arg.MaxPerClient {
			return ErrDemoClientLimit
		}

		if err := evictDemoAccounts(ctx, q, now, arg.MaxActive); err != nil {
			return err
		}

		// Tanpa google_auth_id, akun ini tidak bisa dimasuki lewat OAuth.
		// Domain .invalid menjamin email tidak bentrok dengan akun asli.
		user, err = q.CreateUser(ctx, CreateUserParams{
			Email: fmt.Sprintf("demo-%s@demo.catat.invalid", uuid.NewString()),
			Name:  pgtype.Text{String: "Akun Demo", Valid: true},
		})
		if err != nil {
			return fmt.Errorf("create demo user: %w", err)
		}

		err = q.CreateDemoAccountRecord(ctx, CreateDemoAccountRecordParams{
			UserID:    user.ID,
			ClientKey: arg.ClientKey,
			CreatedAt: now,
			ExpiresAt: pgtype.Timestamptz{Time: arg.ExpiresAt, Valid: true},
		})
		if err != nil {
			return fmt.Errorf("record demo account: %w", err)
		}

		categoryIDs, err := createDefaultCategories(ctx, q, user.ID)
		if err != nil {
			return fmt.Errorf("create demo categories: %w", err)
		}

		location := arg.Location
		if location == nil {
			location = time.UTC
		}
		for _, sample := range demoTransactions(arg.Now, location) {
			categoryID, ok := categoryIDs[sample.Category]
			if !ok {
				return fmt.Errorf("unknown demo category %q", sample.Category)
			}
			_, err := q.CreateTransaction(ctx, CreateTransactionParams{
				UserID:          user.ID,
				CategoryID:      pgtype.Int8{Int64: categoryID, Valid: true},
				Amount:          pgtype.Numeric{Int: big.NewInt(sample.Amount), Valid: true},
				Description:     pgtype.Text{String: sample.Description, Valid: true},
				TransactionDate: pgtype.Timestamptz{Time: sample.Date, Valid: true},
				Type:            sample.Type,
			})
			if err != nil {
				return fmt.Errorf("create demo transaction: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return CreateUserRow{}, err
	}

	return user, nil
}

// evictDemoAccounts menghapus akun demo tertua sampai tersisa tempat untuk satu
// akun baru. Catatan di demo_accounts dibiarkan sampai kedaluwarsa, supaya jatah
// per klien tidak kembali gara-gara penggusuran.
func evictDemoAccounts(ctx context.Context, q *Queries, now pgtype.Timestamptz, maxActive int64) error {
	active, err := q.CountActiveDemoAccounts(ctx, now)
	if err != nil {
		return fmt.Errorf("count active demo accounts: %w", err)
	}
	excess := active - maxActive + 1
	if excess <= 0 {
		return nil
	}

	ids, err := q.ListOldestDemoUsers(ctx, ListOldestDemoUsersParams{
		Now:     now,
		MaxRows: int32(min(excess, math.MaxInt32)),
	})
	if err != nil {
		return fmt.Errorf("list oldest demo users: %w", err)
	}
	if err := q.DeleteUsersByIDs(ctx, ids); err != nil {
		return fmt.Errorf("evict demo users: %w", err)
	}
	if err := q.DeleteCategoriesByUserIDs(ctx, ids); err != nil {
		return fmt.Errorf("evict demo categories: %w", err)
	}
	return nil
}

// PurgeExpiredDemoAccounts menghapus akun demo kedaluwarsa beserta transaksi dan
// kategorinya. Hasilnya jumlah user yang terhapus.
func (store *SQLStore) PurgeExpiredDemoAccounts(ctx context.Context, now time.Time) (int64, error) {
	var deleted int64
	cutoff := pgtype.Timestamptz{Time: now, Valid: true}

	err := pgx.BeginFunc(ctx, store.connPool, func(tx pgx.Tx) error {
		q := store.Queries.WithTx(tx)

		var err error
		deleted, err = q.DeleteExpiredDemoUsers(ctx, cutoff)
		if err != nil {
			return fmt.Errorf("delete expired demo users: %w", err)
		}
		if err := q.DeleteExpiredDemoCategories(ctx, cutoff); err != nil {
			return fmt.Errorf("delete expired demo categories: %w", err)
		}
		if err := q.DeleteExpiredDemoAccountRecords(ctx, cutoff); err != nil {
			return fmt.Errorf("delete expired demo records: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}

	return deleted, nil
}

type demoTransaction struct {
	Category    string
	Type        string
	Description string
	Amount      int64
	Date        time.Time
}

// demoHistoryDays adalah rentang transaksi contoh, sekitar dua bulan.
const demoHistoryDays = 60

// Jam transaksi contoh menurut zona pengguna.
const (
	morning = 8
	noon    = 12
	evening = 18
)

// demoTransactions menyusun transaksi contoh relatif terhadap now, dengan tanggal
// dan jam menurut location. Polanya tetap (tanpa acak) dan tidak ada yang
// bertanggal di masa depan.
func demoTransactions(now time.Time, location *time.Location) []demoTransaction {
	var result []demoTransaction
	today := now.In(location)

	for daysAgo := demoHistoryDays - 1; daysAgo >= 0; daysAgo-- {
		day := today.AddDate(0, 0, -daysAgo)

		add := func(category, txType, description string, amount int64, hour int) {
			date := time.Date(day.Year(), day.Month(), day.Day(), hour, 0, 0, 0, location)
			if date.After(now) {
				date = today
			}
			result = append(result, demoTransaction{
				Category:    category,
				Type:        txType,
				Description: description,
				Amount:      amount,
				Date:        date,
			})
		}
		expense := func(category, description string, amount int64, hour int) {
			add(category, "EXPENSE", description, amount, hour)
		}
		income := func(category, description string, amount int64) {
			add(category, "INCOME", description, amount, morning)
		}

		n := int64(daysAgo)

		expense("Makanan & Minuman", "Makan siang", 20000+(n%5)*5000, noon)
		if daysAgo%2 == 0 {
			expense("Transportasi", "Ojek online", 15000+(n%4)*4000, morning)
		}
		if daysAgo%7 == 3 {
			expense("Belanja Rutin", "Belanja mingguan", 250000+(n%3)*45000, evening)
		}
		if daysAgo%9 == 4 {
			expense("Hiburan", "Nonton dan ngopi", 75000+(n%4)*25000, evening)
		}
		if daysAgo%23 == 11 {
			expense("Kesehatan", "Apotek", 85000, evening)
		}
		if daysAgo%13 == 6 {
			expense("Lain-lain", "Keperluan lain", 50000, evening)
		}

		switch daysAgo % 30 {
		case 27:
			income("Gaji Utama", "Gaji bulanan", 8500000)
		case 25:
			expense("Tagihan & Pulsa", "Listrik dan internet", 575000, noon)
		case 2:
			expense("Tagihan & Pulsa", "Pulsa dan paket data", 100000, noon)
		}

		switch daysAgo {
		case 26:
			income("Investasi", "Dividen reksa dana", 250000)
		case 20:
			income("Bonus/Tunjangan", "Bonus proyek", 1500000)
		}
	}

	return result
}
