package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func withWorkingDir(t *testing.T, dir string) {
	t.Helper()

	originalDir, err := os.Getwd()
	require.NoError(t, err)

	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() {
		_ = os.Chdir(originalDir)
	})
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()

	originalValue, existed := os.LookupEnv(key)
	require.NoError(t, os.Unsetenv(key))
	t.Cleanup(func() {
		if existed {
			require.NoError(t, os.Setenv(key, originalValue))
			return
		}
		require.NoError(t, os.Unsetenv(key))
	})
}

func resetConfigState(t *testing.T) {
	t.Helper()

	originalConfig := config
	config = nil
	t.Cleanup(func() {
		config = originalConfig
	})
}

func TestLoadStringEnv(t *testing.T) {
	t.Run("returns fallback when env is missing", func(t *testing.T) {
		unsetEnv(t, "TEST_CONFIG_STRING")

		require.Equal(t, "fallback", loadStringEnv("TEST_CONFIG_STRING", "fallback"))
	})

	t.Run("returns env value when present", func(t *testing.T) {
		t.Setenv("TEST_CONFIG_STRING", "configured")

		require.Equal(t, "configured", loadStringEnv("TEST_CONFIG_STRING", "fallback"))
	})
}

func TestLoadIntegerEnv(t *testing.T) {
	t.Run("returns fallback when env is missing", func(t *testing.T) {
		unsetEnv(t, "TEST_CONFIG_INT")

		require.Equal(t, 42, loadIntegerEnv("TEST_CONFIG_INT", 42))
	})

	t.Run("returns parsed integer value", func(t *testing.T) {
		t.Setenv("TEST_CONFIG_INT", "19")

		require.Equal(t, 19, loadIntegerEnv("TEST_CONFIG_INT", 42))
	})

	t.Run("returns fallback for invalid integer", func(t *testing.T) {
		t.Setenv("TEST_CONFIG_INT", "invalid")

		require.Equal(t, 42, loadIntegerEnv("TEST_CONFIG_INT", 42))
	})
}

func TestConfigValidate(t *testing.T) {
	t.Run("accepts a non-empty name", func(t *testing.T) {
		cfg := &Config{DBConfig: DBConfig{Name: "finances"}}

		require.NoError(t, cfg.validate())
	})

	t.Run("rejects an empty name", func(t *testing.T) {
		cfg := &Config{}

		err := cfg.validate()
		require.Error(t, err)
		require.ErrorContains(t, err, "DB_NAME is required")
	})
}

func TestLoadConfigUsesEnvironmentValue(t *testing.T) {
	resetConfigState(t)
	withWorkingDir(t, t.TempDir())
	t.Setenv("DB_NAME", "budget")

	cfg, err := LoadConfig()
	require.NoError(t, err)
	require.Equal(t, "budget", cfg.Name)
}

func TestLoadConfigUsesFallbackWhenEnvIsMissing(t *testing.T) {
	resetConfigState(t)
	withWorkingDir(t, t.TempDir())
	unsetEnv(t, "DB_NAME")

	cfg, err := LoadConfig()
	require.NoError(t, err)
	require.Equal(t, "finances", cfg.Name)
}

func TestLoadConfigCachesResult(t *testing.T) {
	resetConfigState(t)
	withWorkingDir(t, t.TempDir())
	t.Setenv("DB_NAME", "first-value")

	firstCfg, err := LoadConfig()
	require.NoError(t, err)
	require.Equal(t, "first-value", firstCfg.Name)

	t.Setenv("DB_NAME", "second-value")

	secondCfg, err := LoadConfig()
	require.NoError(t, err)
	require.Same(t, firstCfg, secondCfg)
	require.Equal(t, "first-value", secondCfg.Name)
}
