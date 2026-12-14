package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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

func TestMiddlewareLabelsByRoutePattern(t *testing.T) {
	t.Parallel()
	m := New()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("GET /broken", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {})
	handler := m.Middleware(ServeMuxRoute(mux))(mux)

	for _, target := range []string{
		"/items/42?user=alice",
		"/items/43",
		"/broken",
		"/no-such-page",
		"/health",
		"/ready",
		"/metrics",
	} {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, target, nil))
	}
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/items/44", nil))
	for _, method := range []string{"X0001", "X0002"} {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, "/items/45", nil))
	}

	body := scrape(t, m)
	for _, want := range []string{
		`http_requests_total{method="GET",route="/items/{id}",status="200"} 2`,
		`http_requests_total{method="GET",route="/broken",status="500"} 1`,
		`http_requests_total{method="GET",route="unmatched",status="404"} 1`,
		`http_requests_total{method="POST",route="unmatched",status="405"} 1`,
		`http_requests_total{method="OTHER",route="unmatched",status="405"} 2`,
		`http_request_duration_seconds_count{method="GET",route="/items/{id}",status="200"} 2`,
		`http_request_duration_seconds_bucket{method="GET",route="/items/{id}",status="200",le="+Inf"} 2`,
		"go_goroutines ",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics output missing %q", want)
		}
	}
	for _, raw := range []string{"/items/42", "/items/43", "alice", "X0001", "/no-such-page", `route="/health"`, `route="/ready"`, `route="/metrics"`} {
		if strings.Contains(body, raw) {
			t.Errorf("metrics output contains raw path or skipped route %q", raw)
		}
	}
}

func TestMiddlewareRecordsPanicsAsServerErrors(t *testing.T) {
	t.Parallel()
	m := New()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /boom", func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})
	handler := m.Middleware(ServeMuxRoute(mux))(mux)

	func() {
		defer func() {
			if p := recover(); p != "boom" {
				t.Errorf("recovered %v, want the handler's panic re-raised", p)
			}
		}()
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/boom", nil))
	}()

	want := `http_requests_total{method="GET",route="/boom",status="500"} 1`
	if body := scrape(t, m); !strings.Contains(body, want) {
		t.Errorf("metrics output missing %q", want)
	}
}

func TestServeMuxRouteStripsMethod(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("/any", func(w http.ResponseWriter, r *http.Request) {})
	route := ServeMuxRoute(mux)

	tests := map[string]string{
		"/items/7": "/items/{id}",
		"/any":     "/any",
		"/missing": "",
	}
	for target, want := range tests {
		if got := route(httptest.NewRequest(http.MethodGet, target, nil)); got != want {
			t.Errorf("route(%s) = %q, want %q", target, got, want)
		}
	}
}
