package api

import (
	"errors"
	"path"
	"strings"
	"time"
	// Cadangan bila sistem tidak punya zoneinfo. Image Docker memasang paket
	// tzdata, yang lebih baru dan dipakai lebih dulu oleh Go.
	_ "time/tzdata"

	"github.com/gin-gonic/gin"
)

var errInvalidTimezone = errors.New("invalid time zone")

// userLocation membaca query tz berisi nama zona IANA. Kosong berarti UTC.
func userLocation(ctx *gin.Context) (*time.Location, error) {
	name := ctx.Query("tz")
	if name == "" || name == "UTC" {
		return time.UTC, nil
	}

	// Nama yang sama juga dikirim ke Postgres, jadi hanya bentuk Area/Lokasi yang
	// diterima. "Local", "localtime", dan sejenisnya berarti zona server.
	if !strings.Contains(name, "/") || path.Clean(name) != name ||
		strings.HasPrefix(name, "posix/") || strings.HasPrefix(name, "right/") {
		return nil, errInvalidTimezone
	}

	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, errInvalidTimezone
	}
	return location, nil
}
