package api

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

const googleCallbackPath = "/users/google/callback"

// formatRequestLog menulis satu baris log per request. Query string callback
// Google memuat kode OAuth, sehingga tidak ikut dicatat.
func formatRequestLog(p gin.LogFormatterParams) string {
	path := p.Path
	if strings.HasPrefix(path, googleCallbackPath+"?") {
		path = googleCallbackPath
	}
	return fmt.Sprintf("[GIN] %s | %3d | %13v | %15s | %-7s %q\n%s",
		p.TimeStamp.Format("2006/01/02 - 15:04:05"),
		p.StatusCode, p.Latency, p.ClientIP, p.Method, path, p.ErrorMessage)
}
