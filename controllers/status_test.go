package controllers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DryWaters/bitofbytes/internal/status"
	"github.com/DryWaters/bitofbytes/templates"
	"github.com/DryWaters/bitofbytes/views"
)

func TestStatusRendersOnlyPublicSnapshot(t *testing.T) {
	calls := 0
	handler := Status{
		Snapshot: func() []status.Entry {
			calls++
			return []status.Entry{
				{Name: "Fast", Up: true, Latency: 142 * time.Millisecond, HasUptime: true, Uptime24h: 1000},
				{Name: "Flaky", Up: true, Latency: 9 * time.Millisecond, HasLastDown: true, LastDownAgo: 5 * time.Minute, HasUptime: true, Uptime24h: 987},
				{Name: "Broken", Up: false, HasLastDown: true, LastDownAgo: 30 * time.Second, HasUptime: true, Uptime24h: 0},
				{Name: "Fresh", Up: true, Latency: 3 * time.Millisecond},
			}
		},
		Page: views.Must(views.ParseFS("testrev", templates.FS, "status/index.gohtml", "base.gohtml")),
	}
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/status?target=http://internal:9000/health", nil))
	if rr.Code != 200 || calls != 1 || rr.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status=%d calls=%d cache=%s", rr.Code, calls, rr.Header().Get("Cache-Control"))
	}
	body := strings.Join(strings.Fields(rr.Body.String()), " ")
	if !strings.Contains(body, `href="/status" aria-current="page"`) {
		t.Error("status link is not marked current")
	}
	for _, want := range []string{
		`<dt>Fast</dt> <dd>Up</dd> <dd class="nc-status__meta">142 ms · Uptime 100.0% (24 h)</dd>`,
		`<dt>Flaky</dt> <dd>Up</dd> <dd class="nc-status__meta">9 ms · Uptime 98.7% (24 h) · Last down 5 min ago</dd>`,
		`<dt>Broken</dt> <dd>Down</dd> <dd class="nc-status__meta">Uptime 0.0% (24 h) · Last down just now</dd>`,
		`<dt>Fresh</dt> <dd>Up</dd> <dd class="nc-status__meta">3 ms · Uptime collecting</dd>`,
	} {
		if strings.Count(body, want) != 1 {
			t.Errorf("missing or duplicate %s", want)
		}
	}
	if got := strings.Count(body, "nc-status__meta"); got != 4 {
		t.Errorf("meta rows=%d want 4", got)
	}
	for _, private := range []string{"internal:9000", "/health", "degraded", "checked", "latency", "endpoint", "error"} {
		if strings.Contains(body, private) {
			t.Errorf("leaked %s", private)
		}
	}
}
