package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	mockdb "github.com/franklindh/catat/db/mock"
	db "github.com/franklindh/catat/db/sqlc"
	"github.com/golang/mock/gomock"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// stubDefaultTransport mengganti transport HTTP global agar tes tidak memanggil Google.
func stubDefaultTransport(t *testing.T, rt roundTripFunc) {
	original := http.DefaultTransport
	http.DefaultTransport = rt
	t.Cleanup(func() { http.DefaultTransport = original })
}

const googleTokenBody = `{"access_token":"google-token","token_type":"Bearer","expires_in":3600}`

func jsonHTTPResponse(r *http.Request, status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    r,
	}
}

func findCookie(t *testing.T, recorder *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	require.FailNow(t, "cookie not found", name)
	return nil
}

func TestGoogleOAuthLoginStateCookie(t *testing.T) {
	testCases := []struct {
		name        string
		redirectURL string
		secure      bool
	}{
		{name: "HTTPS", redirectURL: "https://api.example.com/users/google/callback", secure: true},
		{name: "HTTP", redirectURL: "http://localhost:8080/users/google/callback", secure: false},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			server := newTestServer(t, mockdb.NewMockStore(ctrl))
			server.config.GoogleOAuthRedirectURL = tc.redirectURL
			recorder := httptest.NewRecorder()

			request, err := http.NewRequest(http.MethodGet, "/users/google/login", nil)
			require.NoError(t, err)
			server.router.ServeHTTP(recorder, request)
			require.Equal(t, http.StatusOK, recorder.Code)

			var body map[string]string
			require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
			require.NotEmpty(t, body["state"])

			authURL, err := url.Parse(body["auth_url"])
			require.NoError(t, err)
			require.Equal(t, body["state"], authURL.Query().Get("state"))

			cookie := findCookie(t, recorder, oauthStateCookieName)
			require.Equal(t, body["state"], cookie.Value)
			require.True(t, cookie.HttpOnly)
			require.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
			require.Equal(t, tc.secure, cookie.Secure)
			require.Equal(t, int(oauthStateTTL.Seconds()), cookie.MaxAge)
		})
	}
}

func TestGoogleOAuthCallbackRejectsInvalidState(t *testing.T) {
	testCases := []struct {
		name   string
		cookie string
		query  string
	}{
		{name: "NoCookie", cookie: "", query: "code=abc&state=expected"},
		{name: "NoStateQuery", cookie: "expected", query: "code=abc"},
		{name: "Mismatch", cookie: "expected", query: "code=abc&state=other"},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			stubDefaultTransport(t, func(r *http.Request) (*http.Response, error) {
				t.Errorf("unexpected outbound request to %s", r.URL.Host)
				return nil, http.ErrHandlerTimeout
			})

			server := newTestServer(t, mockdb.NewMockStore(ctrl))
			recorder := httptest.NewRecorder()

			request, err := http.NewRequest(http.MethodGet, "/users/google/callback?"+tc.query, nil)
			require.NoError(t, err)
			if tc.cookie != "" {
				request.AddCookie(&http.Cookie{Name: oauthStateCookieName, Value: tc.cookie})
			}
			server.router.ServeHTTP(recorder, request)

			require.Equal(t, http.StatusTemporaryRedirect, recorder.Code)
			location, err := url.Parse(recorder.Header().Get("Location"))
			require.NoError(t, err)
			require.NotEmpty(t, location.Query().Get("error"))
			require.Empty(t, location.Fragment)
			require.Negative(t, findCookie(t, recorder, oauthStateCookieName).MaxAge)
		})
	}
}

func TestGoogleOAuthCallbackPutsTokenInFragment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	user := randomUser()
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().
		GetUserByGoogleAuthID(gomock.Any(), pgtype.Text{String: user.GoogleAuthID.String, Valid: true}).
		Times(1).
		Return(db.GetUserByGoogleAuthIDRow{ID: user.ID, Role: user.Role, GoogleAuthID: user.GoogleAuthID}, nil)

	stubDefaultTransport(t, func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodPost {
			return jsonHTTPResponse(r, http.StatusOK, googleTokenBody), nil
		}
		require.Equal(t, googleUserInfoURL, r.URL.String())
		require.Equal(t, "Bearer google-token", r.Header.Get("Authorization"))
		return jsonHTTPResponse(r, http.StatusOK, `{"id":"`+user.GoogleAuthID.String+`","email":"`+user.Email+`"}`), nil
	})

	server := newTestServer(t, store)
	recorder := httptest.NewRecorder()

	request, err := http.NewRequest(http.MethodGet, "/users/google/callback?code=abc&state=expected", nil)
	require.NoError(t, err)
	request.AddCookie(&http.Cookie{Name: oauthStateCookieName, Value: "expected"})
	server.router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusTemporaryRedirect, recorder.Code)
	location, err := url.Parse(recorder.Header().Get("Location"))
	require.NoError(t, err)
	require.Equal(t, "/auth/callback", location.Path)
	require.Empty(t, location.RawQuery)

	fragment, err := url.ParseQuery(location.Fragment)
	require.NoError(t, err)
	payload, err := server.tokenMaker.VerifyToken(fragment.Get("access_token"))
	require.NoError(t, err)
	require.Equal(t, user.ID, payload.UserID)

	require.Negative(t, findCookie(t, recorder, oauthStateCookieName).MaxAge)
}

func TestGoogleOAuthCallbackRejectsBadUserInfo(t *testing.T) {
	const completeBody = `{"id":"google-id","email":"user@example.com"}`

	testCases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "Unauthorized", status: http.StatusUnauthorized, body: completeBody},
		{name: "ServerError", status: http.StatusInternalServerError, body: completeBody},
		{name: "EmptyID", status: http.StatusOK, body: `{"email":"user@example.com"}`},
		{name: "EmptyEmail", status: http.StatusOK, body: `{"id":"google-id"}`},
		{name: "EmptyObject", status: http.StatusOK, body: `{}`},
		{name: "InvalidJSON", status: http.StatusOK, body: `not json`},
	}

	for i := range testCases {
		tc := testCases[i]

		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			stubDefaultTransport(t, func(r *http.Request) (*http.Response, error) {
				if r.Method == http.MethodPost {
					return jsonHTTPResponse(r, http.StatusOK, googleTokenBody), nil
				}
				return jsonHTTPResponse(r, tc.status, tc.body), nil
			})

			// Mock tanpa ekspektasi: akses database apa pun menggagalkan tes.
			server := newTestServer(t, mockdb.NewMockStore(ctrl))
			recorder := httptest.NewRecorder()

			request, err := http.NewRequest(http.MethodGet, "/users/google/callback?code=abc&state=expected", nil)
			require.NoError(t, err)
			request.AddCookie(&http.Cookie{Name: oauthStateCookieName, Value: "expected"})
			server.router.ServeHTTP(recorder, request)

			require.Equal(t, http.StatusTemporaryRedirect, recorder.Code)
			location, err := url.Parse(recorder.Header().Get("Location"))
			require.NoError(t, err)
			require.NotEmpty(t, location.Query().Get("error"))
			require.Empty(t, location.Fragment)
		})
	}
}
