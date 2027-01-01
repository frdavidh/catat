package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/franklindh/catat/util"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestClientIPTrustedProxies(t *testing.T) {
	testCases := []struct {
		name       string
		trusted    string
		remoteAddr string
		forwarded  []string
		realIP     string
		expected   string
	}{
		{
			name:       "NoTrustedProxyIgnoresHeaders",
			remoteAddr: "192.0.2.1:1234",
			forwarded:  []string{"203.0.113.9"},
			realIP:     "203.0.113.10",
			expected:   "192.0.2.1",
		},
		{
			name:       "UntrustedRemoteIgnoresHeaders",
			trusted:    "10.0.0.0/8",
			remoteAddr: "192.0.2.1:1234",
			forwarded:  []string{"203.0.113.9"},
			expected:   "192.0.2.1",
		},
		{
			name:       "TrustedProxy",
			trusted:    "10.0.0.0/8, 172.16.0.1",
			remoteAddr: "172.16.0.1:1234",
			forwarded:  []string{"203.0.113.9"},
			expected:   "203.0.113.9",
		},
		{
			name:       "SpoofedLeftEntry",
			trusted:    "10.0.0.0/8",
			remoteAddr: "10.0.0.5:1234",
			forwarded:  []string{"1.1.1.1, 203.0.113.9"},
			expected:   "203.0.113.9",
		},
		{
			name:       "SpoofedSeparateHeaderLine",
			trusted:    "10.0.0.0/8",
			remoteAddr: "10.0.0.5:1234",
			forwarded:  []string{"1.1.1.1", "203.0.113.9"},
			expected:   "203.0.113.9",
		},
		{
			name:       "TrustedProxyIgnoresRealIP",
			trusted:    "10.0.0.0/8",
			remoteAddr: "10.0.0.5:1234",
			realIP:     "203.0.113.10",
			expected:   "10.0.0.5",
		},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			server := newConfiguredTestServer(t, nil, func(config *util.Config) {
				config.TrustedProxies = tc.trusted
			})
			server.router.GET("/test-client-ip", func(ctx *gin.Context) {
				ctx.String(http.StatusOK, ctx.ClientIP())
			})

			request, err := http.NewRequest(http.MethodGet, "/test-client-ip", nil)
			require.NoError(t, err)
			request.RemoteAddr = tc.remoteAddr
			for _, value := range tc.forwarded {
				request.Header.Add("X-Forwarded-For", value)
			}
			if tc.realIP != "" {
				request.Header.Set("X-Real-IP", tc.realIP)
			}

			recorder := httptest.NewRecorder()
			server.router.ServeHTTP(recorder, request)
			require.Equal(t, tc.expected, recorder.Body.String())
		})
	}
}

func TestRateLimitNotBypassedByForwardedHeaders(t *testing.T) {
	server := newTestServer(t, nil)

	var last int
	for i := range 101 {
		request, err := http.NewRequest(http.MethodGet, "/health", nil)
		require.NoError(t, err)
		request.RemoteAddr = "192.0.2.1:1234"
		request.Header.Set("X-Forwarded-For", fmt.Sprintf("203.0.113.%d", i))
		request.Header.Set("X-Real-IP", fmt.Sprintf("198.51.100.%d", i))

		recorder := httptest.NewRecorder()
		server.router.ServeHTTP(recorder, request)
		last = recorder.Code
	}

	require.Equal(t, http.StatusTooManyRequests, last)
}

func TestInvalidTrustedProxiesRejected(t *testing.T) {
	_, err := NewServer(util.Config{
		TokenSymmetricKey: util.RandomString(32),
		FrontendURL:       "http://localhost:3000",
		TrustedProxies:    "not-an-ip",
	}, nil)
	require.ErrorContains(t, err, "TRUSTED_PROXIES")
}
