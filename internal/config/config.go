package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ServerAddr  string
	MetricsAddr string // Empty when METRICS_ADDR=off.
	EnableHSTS  bool   // Set from CSRF_SECURE, a name kept for deployed stacks.
	Logging     LoggingConfig
}

type LoggingConfig struct {
	Level slog.Level
	JSON  bool
}

// LoadEnvConfig reads and validates the process environment.
func LoadEnvConfig() (Config, error) {
	cfg := Config{ServerAddr: os.Getenv("SERVER_ADDRESS")}
	if cfg.ServerAddr == "" {
		return cfg, errors.New("load config: SERVER_ADDRESS environment variable is required")
	}

	secure := os.Getenv("CSRF_SECURE")
	if secure == "" {
		return cfg, errors.New("load config: CSRF_SECURE environment variable is required")
	}
	var err error
	cfg.EnableHSTS, err = strconv.ParseBool(secure)
	if err != nil {
		return cfg, fmt.Errorf("load config: CSRF_SECURE: %w", err)
	}

	cfg.MetricsAddr, err = metricsAddress(os.Getenv("METRICS_ADDR"))
	if err != nil {
		return cfg, err
	}
	cfg.Logging, err = loadLoggingConfig()
	return cfg, err
}

// metricsAddress leaves host resolution to the optional listener, where a
// bind failure is logged and nonfatal.
func metricsAddress(value string) (string, error) {
	addr := strings.TrimSpace(value)
	if addr == "" {
		return ":9464", nil
	}
	if strings.EqualFold(addr, "off") {
		return "", nil
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", errors.New("METRICS_ADDR must be host:port or off")
	}
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		return "", errors.New("METRICS_ADDR port must be numeric (0-65535)")
	}
	return addr, nil
}

func loadLoggingConfig() (LoggingConfig, error) {
	var cfg LoggingConfig
	level := strings.TrimSpace(os.Getenv("LOG_LEVEL"))
	switch strings.ToLower(level) {
	case "debug":
		cfg.Level = slog.LevelDebug
	case "", "info":
		cfg.Level = slog.LevelInfo
	case "warn", "warning":
		cfg.Level = slog.LevelWarn
	case "error":
		cfg.Level = slog.LevelError
	default:
		return cfg, fmt.Errorf("load config: invalid LOG_LEVEL %q", level)
	}

	format := strings.TrimSpace(os.Getenv("LOG_FORMAT"))
	switch strings.ToLower(format) {
	case "", "text":
	case "json":
		cfg.JSON = true
	default:
		return cfg, fmt.Errorf("load config: invalid LOG_FORMAT %q", format)
	}
	return cfg, nil
}
