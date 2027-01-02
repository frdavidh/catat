package api

import (
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	db "github.com/franklindh/catat/db/sqlc"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

// Panjang maksimum isian, dalam karakter. Nilai yang sama dipakai di
// web/src/lib/limits.js.
const (
	maxDescriptionLength = 500
	maxNameLength        = 100
	maxURLLength         = 2048
)

// Kuota baris per akun. Baris yang sudah dihapus (soft delete) ikut dihitung,
// agar hapus lalu buat lagi tidak bisa menumpuk data tanpa batas.
var (
	transactionQuota = db.Quota{Regular: 10000, Demo: 300}
	categoryQuota    = db.Quota{Regular: 100, Demo: 30}
)

// amountPattern: desimal biasa yang muat di numeric(19,4). Tanda, eksponen,
// NaN, dan Infinity tidak lolos.
var amountPattern = regexp.MustCompile(`^[0-9]{1,15}(\.[0-9]{1,4})?$`)

// parseAmount hanya menerima jumlah yang lebih dari 0.
func parseAmount(value string) (pgtype.Numeric, bool) {
	var amount pgtype.Numeric
	if !amountPattern.MatchString(value) || strings.Trim(value, "0.") == "" {
		return amount, false
	}
	if err := amount.Scan(value); err != nil {
		return amount, false
	}
	return amount, true
}

const invalidAmountMessage = "jumlah harus angka lebih dari 0, paling banyak 15 digit dan 4 desimal"

// invalidInput menjawab 400 dengan pesan yang boleh ditampilkan apa adanya.
func invalidInput(ctx *gin.Context, message string) {
	ctx.JSON(http.StatusBadRequest, gin.H{"error": message, "code": "invalid_input"})
}

// checkText menolak isian yang terlalu panjang atau berisi byte NUL, yang
// ditolak Postgres. Bila hasilnya false, response sudah ditulis.
func checkText(ctx *gin.Context, label, value string, max int) bool {
	if utf8.RuneCountInString(value) > max {
		invalidInput(ctx, fmt.Sprintf("%s paling banyak %d karakter", label, max))
		return false
	}
	if strings.ContainsRune(value, 0) {
		invalidInput(ctx, label+" berisi karakter yang tidak diizinkan")
		return false
	}
	return true
}

// clipText memotong nilai dari pihak luar (profil Google) agar sesuai batas.
func clipText(value string, max int) string {
	value = strings.ReplaceAll(value, "\x00", "")
	if runes := []rune(value); len(runes) > max {
		return string(runes[:max])
	}
	return value
}

// quotaExceeded menjawab 403 dengan angka batasnya.
func quotaExceeded(ctx *gin.Context, noun string, err *db.QuotaError) {
	account := "akun ini"
	if err.Demo {
		account = "akun demo"
	}
	ctx.JSON(http.StatusForbidden, gin.H{
		"error": fmt.Sprintf("batas %d %s untuk %s sudah tercapai (yang sudah dihapus ikut dihitung)", err.Limit, noun, account),
		"code":  "quota_exceeded",
		"limit": err.Limit,
	})
}

// clientGroup menentukan satuan pembatasan per klien. IPv6 dikelompokkan per /64
// karena satu pelanggan umumnya memegang satu /64 penuh.
func clientGroup(clientIP string) string {
	ip := net.ParseIP(clientIP)
	switch {
	case ip == nil:
		return clientIP
	case ip.To4() != nil:
		return ip.To4().String()
	default:
		return ip.Mask(net.CIDRMask(64, 128)).String()
	}
}
