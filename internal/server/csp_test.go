package server

import (
	"log/slog"
	"strings"
	"testing"

	"github.com/DryWaters/bitofbytes/internal/config"
	"github.com/DryWaters/bitofbytes/internal/metrics"
)

func TestServerAppliesSecureHeaders(t *testing.T) {
	t.Parallel()
	site := New(config.Config{EnableHSTS: true}, slog.New(slog.DiscardHandler), metrics.New(), "../../static", "")
	headers := get(t, site, "/").Header()
	if csp := headers.Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self';") {
		t.Errorf("missing self-only script policy in %q", csp)
	}
	if headers.Get("Strict-Transport-Security") == "" {
		t.Error("missing HSTS despite EnableHSTS")
	}
}
