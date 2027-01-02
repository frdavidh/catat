package api

import (
	"os"
	"testing"
	"time"

	mockdb "github.com/franklindh/catat/db/mock"
	db "github.com/franklindh/catat/db/sqlc"
	"github.com/franklindh/catat/util"
	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

func newTestServer(t *testing.T, store db.Store) *Server {
	return newConfiguredTestServer(t, store, func(*util.Config) {})
}

func newConfiguredTestServer(t *testing.T, store db.Store, configure func(*util.Config)) *Server {
	config := util.Config{
		TokenSymmetricKey:   util.RandomString(32),
		AccessTokenDuration: time.Minute,
		FrontendURL:         "http://localhost:3000",
	}
	configure(&config)

	// Akun pemilik token dianggap masih ada. Ekspektasi yang dipasang tes lebih
	// dulu tetap didahulukan oleh gomock.
	if mock, ok := store.(*mockdb.MockStore); ok {
		mock.EXPECT().UserExists(gomock.Any(), gomock.Any()).AnyTimes().Return(true, nil)
	}

	server, err := NewServer(config, store)
	require.NoError(t, err)
	return server
}

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}
