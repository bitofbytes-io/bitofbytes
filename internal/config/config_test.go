package config

import (
	"log/slog"
	"strings"
	"testing"
)

func TestLoadEnvConfig(t *testing.T) {
	t.Setenv("SERVER_ADDRESS", "127.0.0.1:8080")
	t.Setenv("CSRF_SECURE", "false")
	t.Setenv("METRICS_ADDR", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("LOG_FORMAT", "")

	defaults := Config{
		ServerAddr:  "127.0.0.1:8080",
		MetricsAddr: ":9464",
		Logging:     LoggingConfig{Level: slog.LevelInfo},
	}
	if got, err := LoadEnvConfig(); err != nil || got != defaults {
		t.Fatalf("LoadEnvConfig() = %+v, %v, want %+v", got, err, defaults)
	}

	t.Run("overrides", func(t *testing.T) {
		t.Setenv("CSRF_SECURE", "true")
		t.Setenv("METRICS_ADDR", " OfF ")
		t.Setenv("LOG_LEVEL", " Warning ")
		t.Setenv("LOG_FORMAT", " JSON ")
		want := Config{
			ServerAddr: "127.0.0.1:8080",
			EnableHSTS: true,
			Logging:    LoggingConfig{Level: slog.LevelWarn, JSON: true},
		}
		if got, err := LoadEnvConfig(); err != nil || got != want {
			t.Fatalf("LoadEnvConfig() = %+v, %v, want %+v", got, err, want)
		}
	})

	for _, tc := range []struct{ key, value string }{
		{"SERVER_ADDRESS", ""},
		{"CSRF_SECURE", ""},
		{"CSRF_SECURE", "sometimes"},
		{"METRICS_ADDR", "localhost"},
		{"METRICS_ADDR", "::1:9464"},
		{"METRICS_ADDR", "[::1:9464"},
		{"METRICS_ADDR", "localhost:"},
		{"METRICS_ADDR", ":http"},
		{"METRICS_ADDR", ":-1"},
		{"METRICS_ADDR", ":+1"},
		{"METRICS_ADDR", ":65536"},
		{"LOG_LEVEL", "trace"},
		{"LOG_FORMAT", "xml"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			t.Setenv(tc.key, tc.value)
			if _, err := LoadEnvConfig(); err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("expected error naming %s, got %v", tc.key, err)
			}
		})
	}

	for input, want := range map[string]string{
		" ":                ":9464",
		":0":               ":0",
		":65535":           ":65535",
		" 127.0.0.1:9464 ": "127.0.0.1:9464",
		"[::1]:9464":       "[::1]:9464",
		"bad host:9464":    "bad host:9464",
	} {
		t.Run("METRICS_ADDR="+input, func(t *testing.T) {
			t.Setenv("METRICS_ADDR", input)
			if cfg, err := LoadEnvConfig(); err != nil || cfg.MetricsAddr != want {
				t.Errorf("metrics address = %q, %v, want %q", cfg.MetricsAddr, err, want)
			}
		})
	}
}
