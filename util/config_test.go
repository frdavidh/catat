package util

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadConfigDemoMode(t *testing.T) {
	// Direktori kosong: konfigurasi hanya berasal dari environment.
	dir := t.TempDir()

	for _, name := range []string{"DEMO_MODE", "DEMO_MAX_ACTIVE_ACCOUNTS", "DEMO_MAX_ACCOUNTS_PER_IP", "TRUSTED_PROXIES"} {
		t.Setenv(name, "")
	}

	config, err := LoadConfig(dir)
	require.NoError(t, err)
	require.False(t, config.DemoMode)
	require.Zero(t, config.DemoMaxActiveAccounts)
	require.Zero(t, config.DemoMaxAccountsPerIP)
	require.Empty(t, config.TrustedProxies)

	t.Setenv("DEMO_MODE", "true")
	t.Setenv("DEMO_MAX_ACTIVE_ACCOUNTS", "50")
	t.Setenv("DEMO_MAX_ACCOUNTS_PER_IP", "3")
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8,192.0.2.1")

	config, err = LoadConfig(dir)
	require.NoError(t, err)
	require.True(t, config.DemoMode)
	require.Equal(t, 50, config.DemoMaxActiveAccounts)
	require.Equal(t, 3, config.DemoMaxAccountsPerIP)
	require.Equal(t, "10.0.0.0/8,192.0.2.1", config.TrustedProxies)
}
