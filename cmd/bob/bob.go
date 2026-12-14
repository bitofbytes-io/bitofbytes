package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/DryWaters/bitofbytes/internal/config"
	"github.com/DryWaters/bitofbytes/internal/metrics"
	"github.com/DryWaters/bitofbytes/internal/server"
	"github.com/DryWaters/bitofbytes/internal/status"
)

var (
	version  = "dev"
	revision = "unknown"
)

func main() {
	cfg, err := config.LoadEnvConfig()
	if err != nil {
		fatal("load configuration", err)
	}

	logger := config.NewLogger(cfg.Logging)
	slog.SetDefault(logger)

	if err := run(cfg, logger); err != nil {
		logger.Error("server exited", "error", err)
		os.Exit(1)
	}
}

// fatal reports a startup failure before the configured logger exists.
func fatal(msg string, err error) {
	slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError})).Error(msg, "error", err)
	os.Exit(1)
}

// shutdownTimeout bounds how long in-flight requests get to finish on
// SIGTERM; it stays under Docker's default 10s stop grace period.
const shutdownTimeout = 5 * time.Second

func run(cfg config.Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	m := metrics.New()
	projectStatus := status.New()
	site := server.New(cfg, logger, m, "static", assetVersion(), projectStatus)

	// Bind first so an address clash only disables metrics.
	ln, err := net.Listen("tcp", cfg.ServerAddr)
	if err != nil {
		return err
	}

	var background sync.WaitGroup
	background.Go(func() { projectStatus.Run(ctx) })
	background.Go(func() { serveMetrics(ctx, cfg.MetricsAddr, m, logger) })

	logger.Info("Starting the server", "address", cfg.ServerAddr, "version", version, "revision", revision)
	err = serve(ctx, ln, site, logger)
	stop()
	background.Wait()
	return err
}

func serveMetrics(ctx context.Context, addr string, m *metrics.Metrics, logger *slog.Logger) {
	if addr == "" {
		logger.Info("Metrics listener disabled")
		return
	}

	logger.Info("Starting the metrics listener", "address", addr)
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err == nil {
		err = serve(ctx, ln, m.Handler(), logger)
	}
	if err != nil {
		logger.Error("metrics listener failed", "address", addr, "error", err)
	}
}

// serve runs either listener until it fails or ctx is done, then gives
// in-flight requests time to finish.
func serve(ctx context.Context, ln net.Listener, handler http.Handler, logger *slog.Logger) error {
	server := &http.Server{
		Handler:           handler,
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	errs := make(chan error, 1)
	go func() { errs <- server.Serve(ln) }()

	select {
	case err := <-errs:
		return err
	case <-ctx.Done():
	}

	logger.Info("Shutting down the server", "address", ln.Addr().String())
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

// assetVersion is the ?v= value on CSS and JS URLs: the git revision in a
// release build. A development build has none, so its assets are never cached
// as immutable and edits show up on reload.
func assetVersion() string {
	if revision == "unknown" {
		return ""
	}
	return revision
}
