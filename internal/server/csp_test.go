package server

import (
	"strings"
	"testing"
)

// The CSP has no 'unsafe-inline' for styles, so pages must not use inline styles.
func TestPagesHaveNoInlineStyles(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()

	for _, page := range pagePaths() {
		body := get(t, handler, page).Body.String()
		if strings.Contains(body, "style=") || strings.Contains(body, "<style") {
			t.Errorf("%s has an inline style", page)
		}
	}
}
