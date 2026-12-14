package server

import (
	"html"
	"strings"
	"testing"

	"github.com/DryWaters/bitofbytes/models"
)

func TestStatusIncludesEveryProjectWithoutDiagnostics(t *testing.T) {
	body := html.UnescapeString(get(t, newTestHandler(), "/status").Body.String())
	projects := models.Projects()
	names, down := strings.Count(body, "<dt>"), strings.Count(body, "<dd>Down</dd>")
	if names != len(projects) || down != len(projects) {
		t.Fatalf("initial status: names=%d down=%d want %d projects", names, down, len(projects))
	}
	for _, project := range projects {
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
