package db

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

// Dini hari di Indonesia masih hari (dan kadang bulan) sebelumnya menurut UTC.
func TestDashboardFollowsUserTimezone(t *testing.T) {
	testCases := []struct {
		zone string
		// Jam setempat pada 1 Maret yang di UTC masih 28 Februari, lalu batasnya.
		earlyHours []string
	}{
		{zone: "Asia/Jayapura", earlyHours: []string{"00:00", "00:30", "08:59", "09:00"}},
		{zone: "Asia/Jakarta", earlyHours: []string{"00:00", "00:30", "06:59", "07:00"}},
	}

	for _, tc := range testCases {
		t.Run(tc.zone, func(t *testing.T) {
			location, err := time.LoadLocation(tc.zone)
			require.NoError(t, err)

			user := createRandomUserTest(t)
			category := createRandomCategoryTest(t, user.ID, "EXPENSE")
			add := func(date time.Time, amount int64) {
				createTransactionWithDate(t, user.ID, category.ID, "EXPENSE", date, pgtype.Numeric{Int: big.NewInt(amount), Valid: true})
			}

			// Satu detik sebelum tengah malam masih milik Februari.
			add(time.Date(2026, time.February, 28, 23, 59, 59, 0, location), 1)
			for _, clock := range tc.earlyHours {
				parsed, err := time.Parse("15:04", clock)
				require.NoError(t, err)
				add(time.Date(2026, time.March, 1, parsed.Hour(), parsed.Minute(), 0, 0, location), 100)
			}

			month := func(m time.Month) (pgtype.Timestamptz, pgtype.Timestamptz) {
				start := time.Date(2026, m, 1, 0, 0, 0, 0, location)
				end := start.AddDate(0, 1, 0).Add(-time.Microsecond)
				return pgtype.Timestamptz{Time: start, Valid: true}, pgtype.Timestamptz{Time: end, Valid: true}
			}
			toFloat := func(value pgtype.Numeric) float64 {
				f, err := value.Float64Value()
				require.NoError(t, err)
				return f.Float64
			}
			trend := func(m time.Month, zone string) map[string]float64 {
				start, end := month(m)
				rows, err := testStore.GetDailyExpenseTrend(context.Background(), GetDailyExpenseTrendParams{
					UserID: user.ID, TransactionDate: start, TransactionDate_2: end, Timezone: zone,
				})
				require.NoError(t, err)
				totals := map[string]float64{}
				for _, row := range rows {
					totals[row.Date.Time.Format(time.DateOnly)] = toFloat(row.TotalAmount)
				}
				return totals
			}

			require.Equal(t, map[string]float64{"2026-03-01": 400}, trend(time.March, tc.zone))
			require.Equal(t, map[string]float64{"2026-02-28": 1}, trend(time.February, tc.zone))

			// Pengelompokan UTC (perilaku lama) menaruh tiga transaksi di tanggal yang salah.
			require.Equal(t, map[string]float64{"2026-02-28": 300, "2026-03-01": 100}, trend(time.March, "UTC"))

			for _, expected := range []struct {
				month time.Month
				total float64
			}{{time.February, 1}, {time.March, 400}} {
				start, end := month(expected.month)
				summary, err := testStore.GetDashboardSummary(context.Background(), GetDashboardSummaryParams{
					UserID: user.ID, TransactionDate: start, TransactionDate_2: end,
				})
				require.NoError(t, err)
				require.Equal(t, expected.total, toFloat(summary.TotalExpense))

				categories, err := testStore.GetExpenseByCategory(context.Background(), GetExpenseByCategoryParams{
					UserID: user.ID, TransactionDate: start, TransactionDate_2: end,
				})
				require.NoError(t, err)
				require.Len(t, categories, 1)
				require.Equal(t, expected.total, toFloat(categories[0].TotalAmount))
			}
		})
	}
}
