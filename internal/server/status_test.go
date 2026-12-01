package server

import (
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DryWaters/bitofbytes/models"
)

func TestStatusIncludesEveryProjectWithoutDiagnostics(t *testing.T) {
	handler := newTestHandler()
	want := len(models.Projects())
	for range 3 {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/status", nil))
		body := html.UnescapeString(rr.Body.String())
		names, down := strings.Count(body, "<dt>"), strings.Count(body, "<dd>Down</dd>")
		if rr.Code != 200 || down != want || names != want {
			t.Fatalf("unexpected initial status page: code=%d project names=%d down statuses=%d, want %d projects", rr.Code, names, down, want)
		}
		for _, project := range models.Projects() {
			if strings.Count(body, "<dt>"+project.Name+"</dt>") != 1 {
				t.Errorf("missing or duplicate %s", project.Name)
			}
		}
		for _, private := range []string{"/health", "/ready", "127.0.0.1", "localhost", "tail209", "degraded", "latency", "data-status", "status-dot"} {
			if strings.Contains(body, private) {
				t.Errorf("status leaks %q", private)
			}
		}
	}
	// Project availability cannot affect the site's own liveness/readiness.
	for _, route := range []string{"/health", "/healthz", "/ready"} {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, route, nil))
		if rr.Code != 200 {
			t.Errorf("%s=%d", route, rr.Code)
		}
	}
}
