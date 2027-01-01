package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRequestLogger(t *testing.T) {
	for _, tt := range []struct {
		code  int
		level string
	}{
		{http.StatusOK, "DEBUG"},
		{http.StatusNotFound, "WARN"},
		{http.StatusInternalServerError, "ERROR"},
	} {
		t.Run(http.StatusText(tt.code), func(t *testing.T) {
			var buf bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
			var observed int
			var elapsed time.Duration
			observe := func(_ *http.Request, status int, duration time.Duration) {
				observed, elapsed = status, duration
			}
			handler := RequestLogger(logger, observe)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.code != http.StatusOK {
					w.WriteHeader(tt.code)
				}
				_, _ = w.Write([]byte("body"))
			}))
			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/healthz", nil))

			if observed != tt.code {
				t.Errorf("observed status = %d, want %d", observed, tt.code)
			}
			for _, want := range []string{
				"http request", "path=/healthz", "bytes=4", "level=" + tt.level,
				"status=" + strconv.Itoa(tt.code), "duration=" + elapsed.String(),
			} {
				if logs := buf.String(); !strings.Contains(logs, want) {
					t.Errorf("log output = %q, want %q", logs, want)
				}
			}
		})
	}
}

func TestLoggingResponseWriterDoesNotAdvertiseUnsupportedInterfaces(t *testing.T) {
	var w http.ResponseWriter = &loggingResponseWriter{ResponseWriter: httptest.NewRecorder()}
	if _, ok := w.(http.Hijacker); ok {
		t.Error("writer unexpectedly implements http.Hijacker")
	}
	if _, ok := w.(http.Pusher); ok {
		t.Error("writer unexpectedly implements http.Pusher")
	}
}

func TestLoggingResponseWriterEarlyHintsIsInformational(t *testing.T) {
	for _, final := range []int{http.StatusOK, http.StatusCreated, http.StatusInternalServerError} {
		t.Run(http.StatusText(final), func(t *testing.T) {
			w := &loggingResponseWriter{ResponseWriter: httptest.NewRecorder()}
			w.WriteHeader(http.StatusEarlyHints)
			w.WriteHeader(final)
			w.WriteHeader(http.StatusInternalServerError)

			if got := w.Status(); got != final {
				t.Errorf("status = %d, want %d", got, final)
			}
		})
	}
}

func TestLoggingResponseWriterSwitchingProtocolsIsFinal(t *testing.T) {
	w := &loggingResponseWriter{ResponseWriter: httptest.NewRecorder()}
	w.WriteHeader(http.StatusSwitchingProtocols)
	w.WriteHeader(http.StatusInternalServerError)

	if got := w.Status(); got != http.StatusSwitchingProtocols {
		t.Errorf("status = %d, want %d", got, http.StatusSwitchingProtocols)
	}
}

func TestLoggingResponseWriterFlushCommitsOK(t *testing.T) {
	rr := httptest.NewRecorder()
	w := &loggingResponseWriter{ResponseWriter: rr}
	w.Flush()
	w.WriteHeader(http.StatusInternalServerError)

	if !rr.Flushed {
		t.Error("Flush did not reach the underlying writer")
	}
	if got := w.Status(); got != http.StatusOK {
		t.Errorf("status = %d, want %d", got, http.StatusOK)
	}
}
