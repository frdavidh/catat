package api

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestFormatRequestLog(t *testing.T) {
	callback := formatRequestLog(gin.LogFormatterParams{Path: "/users/google/callback?state=abc&code=rahasia"})
	require.Contains(t, callback, `"/users/google/callback"`)
	require.NotContains(t, callback, "rahasia")
	require.NotContains(t, callback, "abc")

	other := formatRequestLog(gin.LogFormatterParams{Path: "/dashboard?tz=Asia%2FJayapura", ClientIP: "203.0.113.7"})
	require.Contains(t, other, `"/dashboard?tz=Asia%2FJayapura"`)
	require.Contains(t, other, "203.0.113.7")
}
