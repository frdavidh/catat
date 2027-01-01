package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	mockdb "github.com/franklindh/catat/db/mock"
	db "github.com/franklindh/catat/db/sqlc"
	"github.com/franklindh/catat/util"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func serveDemoRequest(t *testing.T, server *Server, remoteAddr string, headers map[string]string) *httptest.ResponseRecorder {
	request, err := http.NewRequest(http.MethodPost, "/users/demo", nil)
	require.NoError(t, err)
	request.RemoteAddr = remoteAddr
	for name, value := range headers {
		request.Header.Set(name, value)
	}

	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, request)
	return recorder
}

func TestDemoEndpointDisabledByDefault(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	server := newTestServer(t, mockdb.NewMockStore(ctrl))
	recorder := serveDemoRequest(t, server, "192.0.2.1:1234", nil)
	require.Equal(t, http.StatusNotFound, recorder.Code)
}

func TestCreateDemoAccountAPI(t *testing.T) {
	const userID = int64(42)

	testCases := []struct {
		name   string
		err    error
		status int
	}{
		{name: "OK", status: http.StatusCreated},
		{name: "ClientLimit", err: db.ErrDemoClientLimit, status: http.StatusTooManyRequests},
		{name: "Capacity", err: db.ErrDemoCapacity, status: http.StatusServiceUnavailable},
		{name: "InternalError", err: sql.ErrConnDone, status: http.StatusInternalServerError},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			var arg db.CreateDemoAccountParams
			store := mockdb.NewMockStore(ctrl)
			store.EXPECT().
				CreateDemoAccount(gomock.Any(), gomock.Any()).
				Times(1).
				DoAndReturn(func(_ context.Context, got db.CreateDemoAccountParams) (db.CreateUserRow, error) {
					arg = got
					// Role dari database diabaikan: token demo selalu USER.
					return db.CreateUserRow{ID: userID, Role: RoleAdmin}, tc.err
				})

			server := newConfiguredTestServer(t, store, func(config *util.Config) {
				config.DemoMode = true
			})
			recorder := serveDemoRequest(t, server, "192.0.2.1:1234", nil)
			require.Equal(t, tc.status, recorder.Code)

			require.Equal(t, int64(defaultDemoMaxActiveAccounts), arg.MaxActive)
			require.Equal(t, int64(defaultDemoMaxAccountsPerIP), arg.MaxPerClient)
			require.Len(t, arg.ClientKey, 64)
			require.NotContains(t, arg.ClientKey, "192.0.2.1")
			require.WithinDuration(t, arg.Now.Add(demoAccountTTL), arg.ExpiresAt, time.Second)

			if tc.err != nil {
				require.NotContains(t, recorder.Body.String(), "access_token")
				require.NotContains(t, recorder.Body.String(), tc.err.Error())
				return
			}

			var body demoAccountResponse
			require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
			require.Equal(t, "Bearer", body.TokenType)
			require.True(t, body.ExpiresAt.Equal(arg.ExpiresAt))

			payload, err := server.tokenMaker.VerifyToken(body.AccessToken)
			require.NoError(t, err)
			require.Equal(t, userID, payload.UserID)
			require.Equal(t, RoleUser, payload.Role)
			require.False(t, payload.ExpiredAt.After(body.ExpiresAt))
			require.WithinDuration(t, body.ExpiresAt, payload.ExpiredAt, 5*time.Second)
		})
	}
}

func TestCreateDemoAccountUsesConfiguredLimits(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().
		CreateDemoAccount(gomock.Any(), gomock.Any()).
		Times(1).
		DoAndReturn(func(_ context.Context, arg db.CreateDemoAccountParams) (db.CreateUserRow, error) {
			require.Equal(t, int64(7), arg.MaxActive)
			require.Equal(t, int64(3), arg.MaxPerClient)
			return db.CreateUserRow{ID: 1}, nil
		})

	server := newConfiguredTestServer(t, store, func(config *util.Config) {
		config.DemoMode = true
		config.DemoMaxActiveAccounts = 7
		config.DemoMaxAccountsPerIP = 3
	})
	recorder := serveDemoRequest(t, server, "192.0.2.1:1234", nil)
	require.Equal(t, http.StatusCreated, recorder.Code)
}

func TestDemoClientKey(t *testing.T) {
	server := newTestServer(t, nil)

	require.Equal(t, server.demoClientKey("192.0.2.1"), server.demoClientKey("192.0.2.1"))
	require.NotEqual(t, server.demoClientKey("192.0.2.1"), server.demoClientKey("192.0.2.2"))

	require.Equal(t, server.demoClientKey("2001:db8:1:2::1"), server.demoClientKey("2001:db8:1:2:ffff::9"))
	require.NotEqual(t, server.demoClientKey("2001:db8:1:2::1"), server.demoClientKey("2001:db8:1:3::1"))
}
