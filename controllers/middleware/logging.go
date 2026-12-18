package middleware

import (
	"bufio"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"
)

// RequestLogger logs completed requests and reports their status and duration.
func RequestLogger(logger *slog.Logger, observe func(*http.Request, int, time.Duration)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &loggingResponseWriter{ResponseWriter: w}
			defer func() {
				duration := time.Since(start)
				if p := recover(); p != nil {
					observe(r, http.StatusInternalServerError, duration)
					panic(p)
				}

				status := rec.Status()
				observe(r, status, duration)
				level := requestLogLevel(status)
				if !logger.Enabled(r.Context(), level) {
					return
				}
				logger.LogAttrs(r.Context(), level, "http request",
					slog.String("method", r.Method),
					slog.String("path", r.URL.Path),
					slog.Int("status", status),
					slog.Duration("duration", duration),
					slog.Int64("bytes", rec.bytesWritten),
					slog.String("client_ip", clientIP(r)),
					slog.String("forwarded_for", forwardedFor(r)),
				)
			}()
			next.ServeHTTP(rec, r)
		})
	}
}

func requestLogLevel(status int) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case status >= http.StatusBadRequest:
		return slog.LevelWarn
	default:
		return slog.LevelDebug
	}
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func forwardedFor(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if header == "" {
		return ""
	}

	parts := strings.Split(header, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	return strings.Join(parts, ",")
}

type loggingResponseWriter struct {
	http.ResponseWriter
	status       int
	bytesWritten int64
}

func (lrw *loggingResponseWriter) Status() int {
	if lrw.status == 0 {
		return http.StatusOK
	}
	return lrw.status
}

func (lrw *loggingResponseWriter) Unwrap() http.ResponseWriter {
	return lrw.ResponseWriter
}

func (lrw *loggingResponseWriter) recordStatus(code int) {
	// Like net/http, treat 101 as final and other 1xx responses as informational.
	if lrw.status == 0 && (code == http.StatusSwitchingProtocols || code >= http.StatusOK) {
		lrw.status = code
	}
}

func (lrw *loggingResponseWriter) WriteHeader(statusCode int) {
	lrw.recordStatus(statusCode)
	lrw.ResponseWriter.WriteHeader(statusCode)
}

func (lrw *loggingResponseWriter) Write(b []byte) (int, error) {
	lrw.recordStatus(http.StatusOK)
	n, err := lrw.ResponseWriter.Write(b)
	lrw.bytesWritten += int64(n)
	return n, err
}

func (lrw *loggingResponseWriter) Flush() {
	if flusher, ok := lrw.ResponseWriter.(http.Flusher); ok {
		lrw.recordStatus(http.StatusOK)
		flusher.Flush()
	}
}

func (lrw *loggingResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := lrw.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, http.ErrNotSupported
}

func (lrw *loggingResponseWriter) Push(target string, opts *http.PushOptions) error {
	if pusher, ok := lrw.ResponseWriter.(http.Pusher); ok {
		return pusher.Push(target, opts)
	}
	return http.ErrNotSupported
}
