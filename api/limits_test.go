package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	mockdb "github.com/franklindh/catat/db/mock"
	db "github.com/franklindh/catat/db/sqlc"
	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

const testUserID = int64(7)

// serveAs mengirim request bertoken milik testUserID.
func serveAs(t *testing.T, server *Server, role, method, url string, body any) *httptest.ResponseRecorder {
	var payload bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&payload).Encode(body))
	}
	request, err := http.NewRequest(method, url, &payload)
	require.NoError(t, err)
	addAuthorization(t, request, server.tokenMaker, authorizationHeaderBearerType, testUserID, role, time.Minute)

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, request)
	return recorder
}

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	var body map[string]any
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	return body
}

func TestParseAmount(t *testing.T) {
	for _, value := range []string{"1", "0.0001", "12500.50", "007", "999999999999999.9999"} {
		_, ok := parseAmount(value)
		require.True(t, ok, value)
	}

	invalid := []string{
		"", "0", "0.0000", "-1", "+1", "1e3", "NaN", "nan", "Infinity", "-Infinity", "inf",
		"1000000000000000", "1.00001", ".5", "5.", " 5", "5 ", "1,5", "1.000.000", "abc", "0x10",
	}
	for _, value := range invalid {
		_, ok := parseAmount(value)
		require.False(t, ok, value)
	}
}

func TestInputLimits(t *testing.T) {
	long := func(n int) string { return strings.Repeat("é", n) }
	transaction := func(changes gin.H) gin.H {
		body := gin.H{"amount": "1000", "type": "EXPENSE", "transaction_date": "2027-01-01T00:00:00Z"}
		for key, value := range changes {
			body[key] = value
		}
		return body
	}

	testCases := []struct {
		name    string
		method  string
		url     string
		body    gin.H
		message string
	}{
		{"CreateDescription", "POST", "/transactions", transaction(gin.H{"description": long(501)}), "deskripsi paling banyak 500 karakter"},
		{"CreateDescriptionNUL", "POST", "/transactions", transaction(gin.H{"description": "a\x00b"}), "deskripsi berisi karakter yang tidak diizinkan"},
		{"UpdateDescription", "PUT", "/transactions/1", gin.H{"description": long(501)}, "deskripsi paling banyak 500 karakter"},
		{"CreateNaN", "POST", "/transactions", transaction(gin.H{"amount": "NaN"}), invalidAmountMessage},
		{"CreateInfinity", "POST", "/transactions", transaction(gin.H{"amount": "Infinity"}), invalidAmountMessage},
		{"CreateNegative", "POST", "/transactions", transaction(gin.H{"amount": "-5"}), invalidAmountMessage},
		{"CreateTooLarge", "POST", "/transactions", transaction(gin.H{"amount": "1000000000000000"}), invalidAmountMessage},
		{"CreateType", "POST", "/transactions", transaction(gin.H{"type": "TRANSFER"}), ""},
		{"UpdateType", "PUT", "/transactions/1", gin.H{"type": "income"}, ""},
		{"CategoryName", "POST", "/categories", gin.H{"name": long(101)}, "nama kategori paling banyak 100 karakter"},
		{"CategoryIcon", "POST", "/categories", gin.H{"name": "a", "icon_url": strings.Repeat("a", 2049)}, "ikon paling banyak 2048 karakter"},
		{"UpdateCategoryName", "PUT", "/categories/1", gin.H{"name": long(101)}, "nama kategori paling banyak 100 karakter"},
		{"UserName", "PUT", "/user", gin.H{"name": long(101)}, "nama paling banyak 100 karakter"},
		{"UserAvatar", "PUT", "/user", gin.H{"avatar_url": "https://a.test/" + strings.Repeat("a", 2048)}, "URL avatar paling banyak 2048 karakter"},
		{"AdminSearch", "GET", "/admin/users?search=" + strings.Repeat("a", 101), nil, "pencarian paling banyak 100 karakter"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			// Tanpa ekspektasi lain: request tidak boleh sampai ke database.
			server := newTestServer(t, mockdb.NewMockStore(ctrl))
			recorder := serveAs(t, server, RoleAdmin, tc.method, tc.url, tc.body)
			require.Equal(t, http.StatusBadRequest, recorder.Code, recorder.Body.String())

			if tc.message != "" {
				body := decodeBody(t, recorder)
				require.Equal(t, tc.message, body["error"])
				require.Equal(t, "invalid_input", body["code"])
			}
		})
	}
}

func TestInputAtLimitAccepted(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	description := strings.Repeat("😀", maxDescriptionLength)
	name := strings.Repeat("é", maxNameLength)

	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().CreateTransactionWithinQuota(gomock.Any(), gomock.Any(), transactionQuota).
		Return(db.CreateTransactionRow{}, nil)
	store.EXPECT().CreateCategoryWithinQuota(gomock.Any(), gomock.Any(), categoryQuota).
		Return(db.CreateCategoryRow{}, nil)
	server := newTestServer(t, store)

	recorder := serveAs(t, server, RoleUser, "POST", "/transactions", gin.H{
		"amount": "999999999999999.9999", "type": "INCOME", "description": description,
		"transaction_date": "2027-01-01T00:00:00Z",
	})
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())

	recorder = serveAs(t, server, RoleUser, "POST", "/categories", gin.H{"name": name})
	require.Equal(t, http.StatusCreated, recorder.Code, recorder.Body.String())
}

func TestDemoQuotaIsMuchSmaller(t *testing.T) {
	require.LessOrEqual(t, transactionQuota.Demo*10, transactionQuota.Regular)
	require.LessOrEqual(t, categoryQuota.Demo*3, categoryQuota.Regular)
}

func TestQuotaErrors(t *testing.T) {
	transaction := gin.H{"amount": "1", "type": "EXPENSE", "transaction_date": "2027-01-01T00:00:00Z"}
	category := gin.H{"name": "a"}

	testCases := []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"Demo", &db.QuotaError{Limit: 300, Demo: true}, http.StatusForbidden, "batas 300 %s untuk akun demo sudah tercapai (yang sudah dihapus ikut dihitung)"},
		{"Regular", &db.QuotaError{Limit: 10000}, http.StatusForbidden, "batas 10000 %s untuk akun ini sudah tercapai (yang sudah dihapus ikut dihitung)"},
		// Akun terhapus di antara cek token dan penyimpanan.
		{"AccountGone", fmt.Errorf("lock user: %w", pgx.ErrNoRows), http.StatusUnauthorized, ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			store.EXPECT().CreateTransactionWithinQuota(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(db.CreateTransactionRow{}, tc.err)
			store.EXPECT().CreateCategoryWithinQuota(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(db.CreateCategoryRow{}, tc.err)
			server := newTestServer(t, store)

			for url, request := range map[string]struct {
				body gin.H
				noun string
			}{"/transactions": {transaction, "transaksi"}, "/categories": {category, "kategori"}} {
				recorder := serveAs(t, server, RoleUser, "POST", url, request.body)
				require.Equal(t, tc.status, recorder.Code, recorder.Body.String())
				if tc.message != "" {
					body := decodeBody(t, recorder)
					require.Equal(t, fmt.Sprintf(tc.message, request.noun), body["error"])
					require.Equal(t, "quota_exceeded", body["code"])
					require.NotZero(t, body["limit"])
				}
			}
		})
	}
}

func TestGetQuota(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().IsDemoUser(gomock.Any(), testUserID).Return(true, nil)
	store.EXPECT().CountTransactionRows(gomock.Any(), testUserID).Return(int64(123), nil)
	store.EXPECT().CountCategoryRows(gomock.Any(), testUserID).Return(int64(10), nil)

	recorder := serveAs(t, newTestServer(t, store), RoleUser, "GET", "/user/quota", nil)
	require.Equal(t, http.StatusOK, recorder.Code)
	require.JSONEq(t, `{"demo":true,"transactions":{"used":123,"limit":300},"categories":{"used":10,"limit":30}}`,
		recorder.Body.String())
}

func TestDeletedAccountTokenRejected(t *testing.T) {
	routes := []struct{ method, url string }{
		{"GET", "/user"},
		{"GET", "/user/quota"},
		{"GET", "/categories"},
		{"POST", "/categories"},
		{"GET", "/transaction?page_id=1&page_size=5"},
		{"POST", "/transactions"},
		{"DELETE", "/transactions/1"},
		{"GET", "/dashboard/balance"},
		{"GET", "/admin/users"},
		{"DELETE", "/admin/users/2"},
	}

	for _, route := range routes {
		t.Run(route.method+" "+route.url, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			// Dipasang sebelum newTestServer agar didahulukan.
			store.EXPECT().UserExists(gomock.Any(), testUserID).Return(false, nil)

			recorder := serveAs(t, newTestServer(t, store), RoleAdmin, route.method, route.url, nil)
			require.Equal(t, http.StatusUnauthorized, recorder.Code)
		})
	}
}

// Detail error hanya boleh muncul di log, tidak di response.
func TestServerErrorsAreGeneric(t *testing.T) {
	const secret = "SECRET-pg-detail"
	boom := errors.New(secret)
	category := db.GetCategoryRow{ID: 1, UserID: testUserID, Type: "EXPENSE"}
	transaction := db.GetTransactionRow{ID: 1, UserID: testUserID, Type: "EXPENSE"}
	body := gin.H{"amount": "1", "type": "EXPENSE", "transaction_date": "2027-01-01T00:00:00Z"}
	any := gomock.Any()

	testCases := []struct {
		method string
		url    string
		body   gin.H
		stubs  func(s *mockdb.MockStoreMockRecorder)
	}{
		{"GET", "/user", nil, func(s *mockdb.MockStoreMockRecorder) { s.UserExists(any, any).Return(false, boom) }},
		{"GET", "/user", nil, func(s *mockdb.MockStoreMockRecorder) { s.GetUser(any, any).Return(db.GetUserRow{}, boom) }},
		{"PUT", "/user", gin.H{}, func(s *mockdb.MockStoreMockRecorder) { s.GetUser(any, any).Return(db.GetUserRow{}, boom) }},
		{"PUT", "/user", gin.H{}, func(s *mockdb.MockStoreMockRecorder) {
			s.GetUser(any, any).Return(db.GetUserRow{}, nil)
			s.UpdateUser(any, any).Return(db.UpdateUserRow{}, boom)
		}},
		{"DELETE", "/user", nil, func(s *mockdb.MockStoreMockRecorder) { s.DeleteUser(any, any).Return(boom) }},
		{"GET", "/user/quota", nil, func(s *mockdb.MockStoreMockRecorder) { s.IsDemoUser(any, any).Return(false, boom) }},
		{"GET", "/user/quota", nil, func(s *mockdb.MockStoreMockRecorder) {
			s.IsDemoUser(any, any).Return(false, nil)
			s.CountTransactionRows(any, any).Return(int64(0), boom)
		}},
		{"GET", "/user/quota", nil, func(s *mockdb.MockStoreMockRecorder) {
			s.IsDemoUser(any, any).Return(false, nil)
			s.CountTransactionRows(any, any).Return(int64(0), nil)
			s.CountCategoryRows(any, any).Return(int64(0), boom)
		}},
		{"POST", "/categories", gin.H{"name": "a"}, func(s *mockdb.MockStoreMockRecorder) {
			s.CreateCategoryWithinQuota(any, any, any).Return(db.CreateCategoryRow{}, boom)
		}},
		{"GET", "/categories", nil, func(s *mockdb.MockStoreMockRecorder) { s.GetCategoriesByUser(any, any).Return(nil, boom) }},
		{"GET", "/categories/1", nil, func(s *mockdb.MockStoreMockRecorder) { s.GetCategory(any, any).Return(db.GetCategoryRow{}, boom) }},
		{"PUT", "/categories/1", gin.H{"name": "a"}, func(s *mockdb.MockStoreMockRecorder) { s.GetCategory(any, any).Return(db.GetCategoryRow{}, boom) }},
		{"PUT", "/categories/1", gin.H{"name": "a"}, func(s *mockdb.MockStoreMockRecorder) {
			s.GetCategory(any, any).Return(category, nil)
			s.UpdateCategory(any, any).Return(db.UpdateCategoryRow{}, boom)
		}},
		{"DELETE", "/categories/1", nil, func(s *mockdb.MockStoreMockRecorder) { s.GetCategory(any, any).Return(db.GetCategoryRow{}, boom) }},
		{"DELETE", "/categories/1", nil, func(s *mockdb.MockStoreMockRecorder) {
			s.GetCategory(any, any).Return(category, nil)
			s.DeleteCategory(any, any).Return(boom)
		}},
		{"POST", "/transactions", gin.H{"category_id": 1, "amount": "1", "type": "EXPENSE", "transaction_date": "2027-01-01T00:00:00Z"},
			func(s *mockdb.MockStoreMockRecorder) { s.GetCategory(any, any).Return(db.GetCategoryRow{}, boom) }},
		{"POST", "/transactions", body, func(s *mockdb.MockStoreMockRecorder) {
			s.CreateTransactionWithinQuota(any, any, any).Return(db.CreateTransactionRow{}, boom)
		}},
		{"GET", "/transactions/1", nil, func(s *mockdb.MockStoreMockRecorder) { s.GetTransaction(any, any).Return(db.GetTransactionRow{}, boom) }},
		{"GET", "/transaction?page_id=1&page_size=5", nil, func(s *mockdb.MockStoreMockRecorder) { s.ListTransactions(any, any).Return(nil, boom) }},
		{"PUT", "/transactions/1", gin.H{}, func(s *mockdb.MockStoreMockRecorder) { s.GetTransaction(any, any).Return(db.GetTransactionRow{}, boom) }},
		{"PUT", "/transactions/1", gin.H{}, func(s *mockdb.MockStoreMockRecorder) {
			s.GetTransaction(any, any).Return(transaction, nil)
			s.UpdateTransaction(any, any).Return(db.UpdateTransactionRow{}, boom)
		}},
		{"DELETE", "/transactions/1", nil, func(s *mockdb.MockStoreMockRecorder) { s.GetTransaction(any, any).Return(db.GetTransactionRow{}, boom) }},
		{"DELETE", "/transactions/1", nil, func(s *mockdb.MockStoreMockRecorder) {
			s.GetTransaction(any, any).Return(transaction, nil)
			s.DeleteTransaction(any, any).Return(boom)
		}},
		{"GET", "/dashboard", nil, func(s *mockdb.MockStoreMockRecorder) {
			s.GetDashboardSummary(any, any).Return(db.GetDashboardSummaryRow{}, boom)
		}},
		{"GET", "/dashboard/balance", nil, func(s *mockdb.MockStoreMockRecorder) { s.GetTotalBalance(any, any).Return(pgtype.Numeric{}, boom) }},
		{"GET", "/dashboard/expenses-by-category", nil, func(s *mockdb.MockStoreMockRecorder) { s.GetExpenseByCategory(any, any).Return(nil, boom) }},
		{"GET", "/dashboard/daily-expense-trend", nil, func(s *mockdb.MockStoreMockRecorder) { s.GetDailyExpenseTrend(any, any).Return(nil, boom) }},
		{"GET", "/admin/users", nil, func(s *mockdb.MockStoreMockRecorder) { s.ListUsers(any, any).Return(nil, boom) }},
		{"GET", "/admin/users?search=a", nil, func(s *mockdb.MockStoreMockRecorder) { s.SearchUsers(any, any).Return(nil, boom) }},
		{"GET", "/admin/users", nil, func(s *mockdb.MockStoreMockRecorder) {
			s.ListUsers(any, any).Return(nil, nil)
			s.CountUsers(any).Return(int64(0), boom)
		}},
		{"GET", "/admin/users/2", nil, func(s *mockdb.MockStoreMockRecorder) { s.GetUser(any, any).Return(db.GetUserRow{}, boom) }},
		{"PUT", "/admin/users/2/role", gin.H{"role": "USER"}, func(s *mockdb.MockStoreMockRecorder) {
			s.UpdateUserRole(any, any).Return(db.UpdateUserRoleRow{}, boom)
		}},
		{"DELETE", "/admin/users/2", nil, func(s *mockdb.MockStoreMockRecorder) { s.GetUser(any, any).Return(db.GetUserRow{}, boom) }},
		{"DELETE", "/admin/users/2", nil, func(s *mockdb.MockStoreMockRecorder) {
			s.GetUser(any, any).Return(db.GetUserRow{}, nil)
			s.DeleteUser(any, any).Return(boom)
		}},
		{"GET", "/admin/stats", nil, func(s *mockdb.MockStoreMockRecorder) { s.CountUsers(any).Return(int64(0), boom) }},
	}

	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	for _, tc := range testCases {
		t.Run(tc.method+" "+tc.url, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			store := mockdb.NewMockStore(ctrl)
			tc.stubs(store.EXPECT())
			logged.Reset()

			recorder := serveAs(t, newTestServer(t, store), RoleAdmin, tc.method, tc.url, tc.body)
			require.Equal(t, http.StatusInternalServerError, recorder.Code, recorder.Body.String())
			require.JSONEq(t, `{"error":"`+serverErrorMessage+`"}`, recorder.Body.String())
			require.Contains(t, logged.String(), secret)
		})
	}
}

func TestClientGroup(t *testing.T) {
	require.Equal(t, clientGroup("2001:db8:1:2::1"), clientGroup("2001:db8:1:2:ffff:ffff:ffff:ffff"))
	require.NotEqual(t, clientGroup("2001:db8:1:2::1"), clientGroup("2001:db8:1:3::1"))
	require.NotEqual(t, clientGroup("192.0.2.1"), clientGroup("192.0.2.2"))
	// IPv4 yang dibungkus IPv6 tetap dihitung sebagai IPv4 yang sama.
	require.Equal(t, clientGroup("192.0.2.1"), clientGroup("::ffff:192.0.2.1"))
	require.Equal(t, "bukan-ip", clientGroup("bukan-ip"))
}

func TestRateLimitGroupsIPv6(t *testing.T) {
	server := newTestServer(t, nil)
	get := func(address string) int {
		request, err := http.NewRequest(http.MethodGet, "/health", nil)
		require.NoError(t, err)
		request.RemoteAddr = "[" + address + "]:1234"
		recorder := httptest.NewRecorder()
		server.router.ServeHTTP(recorder, request)
		return recorder.Code
	}

	for i := range 100 {
		require.Equal(t, http.StatusOK, get(fmt.Sprintf("2001:db8:1:2::%x", i+1)))
	}
	require.Equal(t, http.StatusTooManyRequests, get("2001:db8:1:2:aaaa::1"))
	require.Equal(t, http.StatusOK, get("2001:db8:1:3::1"))
}

// Selama satu akun demo sedang dibuat, request demo lain tidak boleh ikut
// masuk ke database dan memegang koneksi pool.
func TestDemoCreationDoesNotPileUpOnDatabase(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	entered := make(chan struct{}, 10)
	release := make(chan struct{})

	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().CreateDemoAccount(gomock.Any(), gomock.Any()).Times(2).
		DoAndReturn(func(ctx context.Context, _ db.CreateDemoAccountParams) (db.CreateUserRow, error) {
			_, hasDeadline := ctx.Deadline()
			require.True(t, hasDeadline)
			entered <- struct{}{}
			<-release
			return db.CreateUserRow{ID: 1}, nil
		})
	server := newConfiguredTestServer(t, store, demoConfig)
	server.demoQueueWait = 50 * time.Millisecond

	first := make(chan int)
	go func() { first <- serveDemoRequest(t, server, "192.0.2.1:1", nil).Code }()
	<-entered

	const waiting = 8
	codes := make(chan int, waiting)
	for i := range waiting {
		go func() { codes <- serveDemoRequest(t, server, fmt.Sprintf("192.0.2.%d:1", i+2), nil).Code }()
	}
	for range waiting {
		require.Equal(t, http.StatusServiceUnavailable, <-codes)
	}
	require.Empty(t, entered)

	close(release)
	require.Equal(t, http.StatusCreated, <-first)
	// Giliran sudah dilepas.
	require.Equal(t, http.StatusCreated, serveDemoRequest(t, server, "192.0.2.20:1", nil).Code)
}

func TestClipGoogleProfile(t *testing.T) {
	require.Equal(t, strings.Repeat("é", 100), clipText(strings.Repeat("é", 150), maxNameLength))
	require.Equal(t, "ab", clipText("a\x00b", maxNameLength))
	require.Equal(t, "https://a.test/x.png", googlePicture("https://a.test/x.png"))
	require.Empty(t, googlePicture("https://a.test/"+strings.Repeat("a", 2048)))
}
