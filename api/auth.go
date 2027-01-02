package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	db "github.com/franklindh/catat/db/sqlc"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type googleUserInfo struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

const (
	oauthStateCookieName = "oauth_state"
	oauthStateTTL        = 10 * time.Minute
	googleUserInfoURL    = "https://www.googleapis.com/oauth2/v2/userinfo"
)

// setOAuthStateCookie menulis cookie state OAuth. maxAge negatif menghapusnya.
func (s *Server) setOAuthStateCookie(ctx *gin.Context, value string, maxAge int) {
	http.SetCookie(ctx.Writer, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   strings.HasPrefix(s.config.GoogleOAuthRedirectURL, "https://"),
		SameSite: http.SameSiteLaxMode,
	})
}

// googlePicture membuang URL foto yang melebihi batas; URL terpotong tidak berguna.
func googlePicture(url string) string {
	if clipText(url, maxURLLength) != url {
		return ""
	}
	return url
}

// googleOAuthLogin godoc
// @Summary      Login dengan Google OAuth
// @Description  Mendapatkan URL untuk login menggunakan Google OAuth
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]string  "auth_url dan state untuk redirect"
// @Router       /users/google/login [get]
func (s *Server) googleOAuthLogin(ctx *gin.Context) {
	state := uuid.New().String()

	googleOauthConfig := &oauth2.Config{
		ClientID:     s.config.GoogleOAuthClientID,
		ClientSecret: s.config.GoogleOAuthClientSecret,
		RedirectURL:  s.config.GoogleOAuthRedirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}

	authURL := googleOauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)

	s.setOAuthStateCookie(ctx, state, int(oauthStateTTL.Seconds()))

	ctx.JSON(http.StatusOK, gin.H{
		"auth_url": authURL,
		"state":    state,
	})
}

// googleOAuthCallback godoc
// @Summary      Callback Google OAuth
// @Description  Endpoint callback untuk Google OAuth, memproses autentikasi dan membuat/login user
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        code   query     string  true  "Authorization code dari Google"
// @Param        state  query     string  true  "State, harus sama dengan cookie oauth_state"
// @Success      307    {string}  string  "Redirect ke frontend dengan access_token di URL fragment"
// @Failure      307    {string}  string  "Redirect ke frontend dengan error message"
// @Router       /users/google/callback [get]
func (s *Server) googleOAuthCallback(ctx *gin.Context) {
	frontendURL := s.config.FrontendURL
	if frontendURL == "" {
		frontendURL = "http://localhost:5173"
	}

	redirectWithError := func(message string) {
		redirectURL := fmt.Sprintf("%s/auth/callback?error=%s", frontendURL, url.QueryEscape(message))
		ctx.Redirect(http.StatusTemporaryRedirect, redirectURL)
	}

	// State hanya berlaku sekali: cookie dihapus apa pun hasilnya.
	expectedState, cookieErr := ctx.Cookie(oauthStateCookieName)
	s.setOAuthStateCookie(ctx, "", -1)
	if cookieErr != nil || expectedState == "" ||
		subtle.ConstantTimeCompare([]byte(expectedState), []byte(ctx.Query("state"))) != 1 {
		redirectWithError("Sesi login tidak valid, silakan coba lagi")
		return
	}

	code := ctx.Query("code")
	if code == "" {
		redirectWithError("Kode autentikasi tidak ditemukan")
		return
	}

	googleOauthConfig := &oauth2.Config{
		ClientID:     s.config.GoogleOAuthClientID,
		ClientSecret: s.config.GoogleOAuthClientSecret,
		RedirectURL:  s.config.GoogleOAuthRedirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}

	token, err := googleOauthConfig.Exchange(context.Background(), code)
	if err != nil {
		redirectWithError("Gagal memverifikasi dengan Google")
		return
	}

	// Token dikirim lewat header agar tidak ikut tercatat sebagai bagian dari URL.
	userInfoRequest, err := http.NewRequestWithContext(ctx.Request.Context(), http.MethodGet, googleUserInfoURL, nil)
	if err != nil {
		redirectWithError("Gagal mengambil data dari Google")
		return
	}
	userInfoRequest.Header.Set("Authorization", "Bearer "+token.AccessToken)

	resp, err := http.DefaultClient.Do(userInfoRequest)
	if err != nil {
		redirectWithError("Gagal mengambil data dari Google")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		redirectWithError("Gagal mengambil data dari Google")
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		redirectWithError("Gagal membaca data user")
		return
	}

	var userInfo googleUserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		redirectWithError("Gagal memproses data user")
		return
	}

	// Tanpa pengecekan ini, respons kosong bisa membuat atau memasuki akun ber-ID kosong.
	if userInfo.ID == "" || userInfo.Email == "" {
		redirectWithError("Data akun Google tidak lengkap")
		return
	}

	googleAuthID := pgtype.Text{String: userInfo.ID, Valid: true}

	user, err := s.store.GetUserByGoogleAuthID(ctx, googleAuthID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			arg := db.CreateUserParams{
				Email:        userInfo.Email,
				Name:         pgtype.Text{String: clipText(userInfo.Name, maxNameLength), Valid: true},
				AvatarUrl:    pgtype.Text{String: googlePicture(userInfo.Picture), Valid: true},
				GoogleAuthID: googleAuthID,
			}

			_, createErr := s.store.CreateUser(ctx, arg)
			if createErr != nil {
				if pqErr, ok := createErr.(*pgconn.PgError); ok && pqErr.Code == "23505" {
					redirectWithError("Email sudah terdaftar")
					return
				}
				redirectWithError("Gagal membuat akun")
				return
			}
			user, err = s.store.GetUserByGoogleAuthID(ctx, googleAuthID)
			if err != nil {
				redirectWithError("Gagal mengambil data akun")
				return
			}

			if seedErr := s.store.CreateDefaultCategories(ctx, user.ID); seedErr != nil {
				fmt.Printf("Warning: failed to create default categories for user %d: %v\n", user.ID, seedErr)
			}
		} else {
			redirectWithError("Gagal mengambil data akun")
			return
		}
	}

	accessToken, err := s.tokenMaker.CreateToken(user.ID, user.Role, s.config.AccessTokenDuration)
	if err != nil {
		redirectWithError("Gagal membuat sesi")
		return
	}

	// Fragment tidak ikut terkirim ke server, jadi token tidak masuk access log atau header Referer.
	redirectURL := fmt.Sprintf("%s/auth/callback#access_token=%s", frontendURL, url.QueryEscape(accessToken))
	ctx.Redirect(http.StatusTemporaryRedirect, redirectURL)
}
