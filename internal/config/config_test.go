package config

import (
	"testing"
)

func withTempEnv(env map[string]string, fn func(t *testing.T)) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()
		// Valid logging defaults so a stray LOG_LEVEL or LOG_FORMAT in the
		// developer's environment cannot fail unrelated cases.
		t.Setenv("LOG_LEVEL", "info")
		t.Setenv("LOG_FORMAT", "text")
		for k, v := range env {
			t.Setenv(k, v)
		}
		fn(t)
	}
}

func TestLoadEnvConfigRequiresEnv(t *testing.T) {
	t.Run("errors when server address missing", withTempEnv(map[string]string{
		"SERVER_ADDRESS": "",
		"CSRF_SECURE":    "true",
	}, func(t *testing.T) {
		if _, err := LoadEnvConfig(); err == nil {
			t.Fatalf("expected error when SERVER_ADDRESS missing")
		}
	}))

	t.Run("errors when csrf secure missing", withTempEnv(map[string]string{
		"SERVER_ADDRESS": "127.0.0.1:8080",
		"CSRF_SECURE":    "",
	}, func(t *testing.T) {
		if _, err := LoadEnvConfig(); err == nil {
			t.Fatalf("expected error when CSRF_SECURE missing")
		}
	}))

	t.Run("loads config from env", withTempEnv(map[string]string{
		"SERVER_ADDRESS": "127.0.0.1:8080",
		"CSRF_SECURE":    "false",
	}, func(t *testing.T) {
		cfg, err := LoadEnvConfig()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cfg.Server.Address != "127.0.0.1:8080" {
			t.Fatalf("expected server address from env, got %q", cfg.Server.Address)
		}
		if cfg.HTTPS.Secure {
			t.Fatalf("expected HTTPS secure false from env")
		}
	}))

	t.Run("loads secure HTTPS from env", withTempEnv(map[string]string{
		"SERVER_ADDRESS": "127.0.0.1:8080",
		"CSRF_SECURE":    "true",
	}, func(t *testing.T) {
		cfg, err := LoadEnvConfig()
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if !cfg.HTTPS.Secure {
			t.Fatalf("expected HTTPS secure true from env")
		}
	}))
}

func TestLoadEnvConfigMetricsAddress(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want string
	}{
		{name: "defaults when unset", env: "", want: ":9464"},
		{name: "uses the configured address", env: "127.0.0.1:9100", want: "127.0.0.1:9100"},
		{name: "off disables the listener", env: "off", want: ""},
		{name: "off is case insensitive", env: " OFF ", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, withTempEnv(map[string]string{
			"SERVER_ADDRESS": "127.0.0.1:8080",
			"CSRF_SECURE":    "false",
			"METRICS_ADDR":   tt.env,
		}, func(t *testing.T) {
			cfg, err := LoadEnvConfig()
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if cfg.Metrics.Address != tt.want {
				t.Fatalf("metrics address = %q, want %q", cfg.Metrics.Address, tt.want)
			}
		}))
	}
}
