package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	mockdb "github.com/franklindh/catat/db/mock"
	db "github.com/franklindh/catat/db/sqlc"
	"github.com/franklindh/catat/util"
	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

var dashboardPaths = []string{"/dashboard", "/dashboard/expenses-by-category", "/dashboard/daily-expense-trend"}

func TestUserLocation(t *testing.T) {
	testCases := []struct {
		query string
		name  string
		valid bool
	}{
		{query: "", name: "UTC", valid: true},
		{query: "UTC", name: "UTC", valid: true},
		{query: "Asia/Jayapura", name: "Asia/Jayapura", valid: true},
		{query: "Asia/Jakarta", name: "Asia/Jakarta", valid: true},
		{query: "America/Argentina/Buenos_Aires", name: "America/Argentina/Buenos_Aires", valid: true},
		{query: "Local"},
		{query: "localtime"},
		{query: "posixrules"},
		{query: "Mars/Olympus"},
		{query: "../etc/passwd"},
		{query: "/etc/localtime"},
		{query: "Asia//Jakarta"},
		{query: "posix/Asia/Jakarta"},
		{query: "+09:00"},
		{query: "Asia/Jakarta'; DROP TABLE users; --"},
	}

	for _, tc := range testCases {
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		request, err := http.NewRequest(http.MethodGet, "/", nil)
		require.NoError(t, err)
		values := request.URL.Query()
		values.Set("tz", tc.query)
		request.URL.RawQuery = values.Encode()
		ctx.Request = request

		location, err := userLocation(ctx)
		if !tc.valid {
			require.ErrorIs(t, err, errInvalidTimezone, tc.query)
			continue
		}
		require.NoError(t, err, tc.query)
		require.Equal(t, tc.name, location.String())
	}
}

// expectRange menangkap rentang yang diteruskan handler dashboard ke store.
func expectRange(store *mockdb.MockStore, path string, check func(start, end pgtype.Timestamptz, zone string)) {
	switch path {
	case "/dashboard":
		store.EXPECT().GetDashboardSummary(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, arg db.GetDashboardSummaryParams) (db.GetDashboardSummaryRow, error) {
				check(arg.TransactionDate, arg.TransactionDate_2, "")
				return db.GetDashboardSummaryRow{}, nil
			})
	case "/dashboard/expenses-by-category":
		store.EXPECT().GetExpenseByCategory(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, arg db.GetExpenseByCategoryParams) ([]db.GetExpenseByCategoryRow, error) {
				check(arg.TransactionDate, arg.TransactionDate_2, "")
				return nil, nil
			})
	default:
		store.EXPECT().GetDailyExpenseTrend(gomock.Any(), gomock.Any()).
			DoAndReturn(func(_ context.Context, arg db.GetDailyExpenseTrendParams) ([]db.GetDailyExpenseTrendRow, error) {
				check(arg.TransactionDate, arg.TransactionDate_2, arg.Timezone)
				return nil, nil
			})
	}
}

func serveDashboard(t *testing.T, server *Server, url string) *httptest.ResponseRecorder {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	require.NoError(t, err)
	addAuthorization(t, request, server.tokenMaker, authorizationHeaderBearerType, 1, RoleUser, time.Minute)

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, request)
	return recorder
}

func TestDashboardDateRangeUsesTimezone(t *testing.T) {
	testCases := []struct {
		name  string
		query string
		zone  string
		start string
		end   string
	}{
		{
			name:  "WIT",
			query: "start_date=2026-03-01&end_date=2026-03-31&tz=Asia/Jayapura",
			zone:  "Asia/Jayapura",
			start: "2026-02-28T15:00:00Z",
			end:   "2026-03-31T14:59:59.999999Z",
		},
		{
			name:  "WIB",
			query: "start_date=2026-03-01&end_date=2026-03-31&tz=Asia/Jakarta",
			zone:  "Asia/Jakarta",
			start: "2026-02-28T17:00:00Z",
			end:   "2026-03-31T16:59:59.999999Z",
		},
		{
			name:  "DefaultUTC",
			query: "start_date=2026-03-01&end_date=2026-03-01",
			zone:  "UTC",
			start: "2026-03-01T00:00:00Z",
			end:   "2026-03-01T23:59:59.999999Z",
		},
		{
			name:  "RFC3339KeepsInstant",
			query: "start_date=2026-03-01T01:00:00Z&end_date=2026-03-02T01:00:00Z&tz=Asia/Jayapura",
			zone:  "Asia/Jayapura",
			start: "2026-03-01T01:00:00Z",
			end:   "2026-03-02T01:00:00Z",
		},
	}

	for _, tc := range testCases {
		for _, path := range dashboardPaths {
			t.Run(tc.name+path, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()

				store := mockdb.NewMockStore(ctrl)
				expectRange(store, path, func(start, end pgtype.Timestamptz, zone string) {
					require.Equal(t, tc.start, start.Time.UTC().Format(time.RFC3339Nano))
					require.Equal(t, tc.end, end.Time.UTC().Format(time.RFC3339Nano))
					if path == "/dashboard/daily-expense-trend" {
						require.Equal(t, tc.zone, zone)
					}
				})

				recorder := serveDashboard(t, newTestServer(t, store), path+"?"+tc.query)
				require.Equal(t, http.StatusOK, recorder.Code)
			})
		}
	}
}

func TestDashboardDefaultRangeUsesLocalDays(t *testing.T) {
	location, err := time.LoadLocation("Asia/Jayapura")
	require.NoError(t, err)

	for _, path := range dashboardPaths {
		ctrl := gomock.NewController(t)
		store := mockdb.NewMockStore(ctrl)
		before := time.Now().In(location)
		expectRange(store, path, func(start, end pgtype.Timestamptz, _ string) {
			first, last := start.Time.In(location), end.Time.In(location)
			require.Equal(t, "00:00:00", first.Format(time.TimeOnly))
			require.Equal(t, "23:59:59", last.Format(time.TimeOnly))
			require.Equal(t, before.Format(time.DateOnly), last.Format(time.DateOnly))
			require.Equal(t, before.AddDate(0, 0, -29).Format(time.DateOnly), first.Format(time.DateOnly))
		})

		recorder := serveDashboard(t, newTestServer(t, store), path+"?tz=Asia/Jayapura")
		require.Equal(t, http.StatusOK, recorder.Code)
		ctrl.Finish()
	}
}

func TestInvalidTimezoneRejected(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Mock tanpa ekspektasi: store tidak boleh dipanggil.
	server := newConfiguredTestServer(t, mockdb.NewMockStore(ctrl), func(config *util.Config) {
		config.DemoMode = true
	})

	for _, path := range dashboardPaths {
		recorder := serveDashboard(t, server, path+"?tz=Mars/Olympus")
		require.Equal(t, http.StatusBadRequest, recorder.Code, path)
		require.Contains(t, recorder.Body.String(), "invalid time zone")
	}

	request, err := http.NewRequest(http.MethodPost, "/users/demo?tz=Local", nil)
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestDemoAccountReceivesTimezone(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().
		CreateDemoAccount(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, arg db.CreateDemoAccountParams) (db.CreateUserRow, error) {
			require.Equal(t, "Asia/Jayapura", arg.Location.String())
			return db.CreateUserRow{ID: 1}, nil
		})

	server := newConfiguredTestServer(t, store, func(config *util.Config) {
		config.DemoMode = true
	})
	request, err := http.NewRequest(http.MethodPost, "/users/demo?tz=Asia/Jayapura", nil)
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusCreated, recorder.Code)
}
