package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net"
	"net/http"
	"time"

	db "github.com/franklindh/catat/db/sqlc"
	"github.com/franklindh/catat/util"
	"github.com/gin-gonic/gin"
)

const (
	demoAccountTTL    = 24 * time.Hour
	demoPurgeInterval = 10 * time.Minute

	defaultDemoMaxActiveAccounts = 200
	defaultDemoMaxAccountsPerIP  = 10
)

type demoAccountResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// demoClientKey mengubah IP klien menjadi kunci anonim untuk batas per IP.
// IPv6 dikelompokkan per /64 karena satu pelanggan umumnya memegang satu /64 penuh.
func (s *Server) demoClientKey(clientIP string) string {
	if ip := net.ParseIP(clientIP); ip != nil && ip.To4() == nil {
		clientIP = ip.Mask(net.CIDRMask(64, 128)).String()
	}

	mac := hmac.New(sha256.New, []byte(s.config.TokenSymmetricKey))
	mac.Write([]byte("demo-client:" + clientIP))
	return hex.EncodeToString(mac.Sum(nil))
}

// createDemoAccount godoc
// @Summary      Buat akun demo
// @Description  Membuat akun sementara (24 jam) berisi data contoh tanpa login. Hanya tersedia bila DEMO_MODE=true, selain itu 404.
// @Tags         Authentication
// @Produce      json
// @Param        tz   query     string  false  "Zona waktu IANA untuk tanggal data contoh (default UTC)"
// @Success      201  {object}  demoAccountResponse
// @Failure      400  {object}  map[string]string  "Zona waktu tidak valid"
// @Failure      429  {object}  map[string]string  "Batas akun demo per IP atau rate limit tercapai"
// @Failure      500  {object}  map[string]string  "Internal server error"
// @Failure      503  {object}  map[string]string  "Akun demo aktif sudah penuh"
// @Router       /users/demo [post]
func (s *Server) createDemoAccount(ctx *gin.Context) {
	location, err := userLocation(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, util.ErrorResponse(err))
		return
	}

	now := time.Now()
	expiresAt := now.Add(demoAccountTTL).Truncate(time.Second)

	maxActive := s.config.DemoMaxActiveAccounts
	if maxActive <= 0 {
		maxActive = defaultDemoMaxActiveAccounts
	}
	maxPerIP := s.config.DemoMaxAccountsPerIP
	if maxPerIP <= 0 {
		maxPerIP = defaultDemoMaxAccountsPerIP
	}

	user, err := s.store.CreateDemoAccount(ctx.Request.Context(), db.CreateDemoAccountParams{
		ClientKey:    s.demoClientKey(ctx.ClientIP()),
		Location:     location,
		Now:          now,
		ExpiresAt:    expiresAt,
		MaxActive:    int64(maxActive),
		MaxPerClient: int64(maxPerIP),
	})
	if err != nil {
		switch {
		case errors.Is(err, db.ErrDemoClientLimit):
			ctx.JSON(http.StatusTooManyRequests, util.ErrorResponse(errors.New("batas akun demo untuk jaringan ini sudah tercapai, coba lagi besok")))
		case errors.Is(err, db.ErrDemoCapacity):
			ctx.JSON(http.StatusServiceUnavailable, util.ErrorResponse(errors.New("akun demo sedang penuh, coba lagi nanti")))
		default:
			log.Printf("failed to create demo account: %v", err)
			ctx.JSON(http.StatusInternalServerError, util.ErrorResponse(errors.New("gagal membuat akun demo")))
		}
		return
	}

	// Dikurangi satu detik agar token tidak pernah hidup lebih lama dari akunnya.
	accessToken, err := s.tokenMaker.CreateToken(user.ID, RoleUser, time.Until(expiresAt)-time.Second)
	if err != nil {
		log.Printf("failed to create demo token: %v", err)
		ctx.JSON(http.StatusInternalServerError, util.ErrorResponse(errors.New("gagal membuat sesi demo")))
		return
	}

	ctx.JSON(http.StatusCreated, demoAccountResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresAt:   expiresAt.UTC(),
	})
}

// runDemoPurge menghapus akun demo kedaluwarsa secara berkala sampai ctx selesai.
// Tetap jalan saat DEMO_MODE mati, supaya akun yang tersisa ikut terhapus.
func (s *Server) runDemoPurge(ctx context.Context) {
	ticker := time.NewTicker(demoPurgeInterval)
	defer ticker.Stop()

	for {
		deleted, err := s.store.PurgeExpiredDemoAccounts(ctx, time.Now())
		if err != nil {
			log.Printf("failed to purge expired demo accounts: %v", err)
		} else if deleted > 0 {
			log.Printf("purged %d expired demo accounts", deleted)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
