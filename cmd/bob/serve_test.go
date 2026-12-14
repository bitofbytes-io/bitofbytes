package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/DryWaters/bitofbytes/internal/metrics"
)

func TestServeExposesMetricsUntilContextIsDone(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- serve(ctx, ln, metrics.New().Handler(), slog.New(slog.DiscardHandler)) }()

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://" + ln.Addr().String() + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	body, readErr := io.ReadAll(resp.Body)
	if err := resp.Body.Close(); err != nil {
		t.Fatal(err)
	}
	if readErr != nil {
		t.Fatal(readErr)
	}
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte("go_goroutines")) {
		t.Fatalf("GET /metrics = %d, body missing go_goroutines", resp.StatusCode)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve returned %v, want nil after shutdown", err)
		}
	case <-time.After(shutdownTimeout + time.Second):
		t.Fatal("serve did not return after the context was done")
	}
}

func TestServeReturnsListenerError(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}

	if err := serve(t.Context(), ln, http.NotFoundHandler(), slog.New(slog.DiscardHandler)); err == nil {
		t.Fatal("serve returned nil for a listener that cannot accept")
	}
}

func TestMetricsBindFailureIsLogged(t *testing.T) {
	t.Parallel()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	var logs bytes.Buffer
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	serveMetrics(ctx, ln.Addr().String(), metrics.New(), slog.New(slog.NewTextHandler(&logs, nil)))
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	if ctx.Err() != nil || !strings.Contains(logs.String(), "metrics listener failed") {
		t.Fatalf("expected immediate logged bind failure, got %q", logs.String())
	}
}

func TestMetricsDisabledReturnsPromptly(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		serveMetrics(t.Context(), "", metrics.New(), slog.New(slog.NewTextHandler(&logs, nil)))
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("serveMetrics did not return for an empty address")
	}
	if !strings.Contains(logs.String(), "Metrics listener disabled") {
		t.Fatalf("expected the disabled metrics listener to be logged, got %q", logs.String())
	}
}
