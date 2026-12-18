package metrics

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DryWaters/bitofbytes/controllers/middleware"
)

func scrape(t *testing.T, m *Metrics) string {
	t.Helper()
	rr := httptest.NewRecorder()
	m.Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /metrics = %d, want 200", rr.Code)
	}
	return rr.Body.String()
}

func TestObserveLabelsAndSkipsProbes(t *testing.T) {
	t.Parallel()
	m := New()
	for _, tc := range []struct {
		method, target, pattern string
		status                  int
	}{
		{"GET", "/items/42?user=alice", "GET /items/{id}", 200},
		{"GET", "/items/43", "GET /items/{id}", 200},
		{"POST", "/items/44", "", 405},
		{"X0001", "/items/45", "", 405},
		{"X0002", "/items/45", "", 405},
	} {
		r := httptest.NewRequest(tc.method, tc.target, nil)
		r.Pattern = tc.pattern
		m.Observe(r, tc.status, time.Millisecond)
	}
	for _, path := range []string{"/health", "/healthz", "/ready", "/metrics"} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Pattern = "GET " + path
		m.Observe(r, http.StatusOK, time.Millisecond)
	}

	body := scrape(t, m)
	for _, want := range []string{
		`http_requests_total{method="GET",route="/items/{id}",status="200"} 2`,
		`http_requests_total{method="POST",route="unmatched",status="405"} 1`,
		`http_requests_total{method="OTHER",route="unmatched",status="405"} 2`,
		`http_request_duration_seconds_count{method="GET",route="/items/{id}",status="200"} 2`,
		`http_request_duration_seconds_bucket{method="GET",route="/items/{id}",status="200",le="+Inf"} 2`,
	} {
		if !strings.Contains(body, "\n"+want+"\n") {
			t.Errorf("metrics output missing %q", want)
		}
	}
	for _, raw := range []string{"alice", "X0001", `route="/health"`, `route="/healthz"`, `route="/ready"`, `route="/metrics"`} {
		if strings.Contains(body, raw) {
			t.Errorf("metrics output contains %q", raw)
		}
	}
}

func TestPanicsRecordedAsServerErrors(t *testing.T) {
	t.Parallel()
	m := New()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /boom", func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})
	handler := middleware.RequestLogger(slog.New(slog.DiscardHandler), m.Observe)(mux)

	func() {
		defer func() {
			if p := recover(); p != "boom" {
				t.Errorf("recovered %v, want the handler's panic re-raised", p)
			}
		}()
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/boom", nil))
	}()

	want := `http_requests_total{method="GET",route="/boom",status="500"} 1`
	if body := scrape(t, m); !strings.Contains(body, "\n"+want+"\n") {
		t.Errorf("metrics output missing %q", want)
	}
}
