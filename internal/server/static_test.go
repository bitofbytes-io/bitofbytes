package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/DryWaters/bitofbytes/internal/config"
	"github.com/DryWaters/bitofbytes/internal/metrics"
)

func TestStaticDirectoriesAreNotListed(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()

	for _, path := range []string{"/static/", "/static/projects/", "/static/projects", "/static/projects/noted/"} {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code != http.StatusNotFound {
			t.Errorf("%s status = %d, want %d", path, rr.Code, http.StatusNotFound)
		}
		if strings.Contains(rr.Body.String(), "<a href=") {
			t.Errorf("%s lists its contents", path)
		}
	}
}

func TestStaticCacheControl(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()

	for _, tt := range []struct{ path, want string }{
		{"/static/styles.css?v=" + testAssetVersion, "public, max-age=31536000, immutable"},
		{"/static/nocturne.js?v=" + testAssetVersion, "public, max-age=31536000, immutable"},
		{"/static/styles.css", "no-cache"},
		{"/static/styles.css?v=otherrelease", "no-cache"},
		{"/static/projects/noted/local-library.webp", "no-cache"},
		{"/favicon.ico", "no-cache"},
	} {
		rr := get(t, handler, tt.path)
		if got := rr.Header().Get("Cache-Control"); got != tt.want {
			t.Errorf("%s Cache-Control = %q, want %q", tt.path, got, tt.want)
		}
	}
}

// Check the declared values here. The browser smoke test checks the cascade.
func TestThemeTokensMatchDesignSystem(t *testing.T) {
	t.Parallel()
	css, err := os.ReadFile("../../static/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../../docs/design/nocturne/tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	type token struct{ Name, Value, Light string }
	var doc struct {
		Color, Shadow struct{ Tokens []token }
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	design := map[string][2]string{}
	for _, tok := range append(doc.Color.Tokens, doc.Shadow.Tokens...) {
		design["--"+tok.Name] = [2]string{tok.Value, tok.Light}
	}

	prop := regexp.MustCompile(`(--[\w-]+)\s*:\s*([^;]+);`)
	for i, selector := range []string{`:root`, `@media\s*\(prefers-color-scheme:\s*light\)\s*\{\s*:root`} {
		block := regexp.MustCompile(selector + `\s*\{([^}]*)\}`).FindStringSubmatch(string(css))
		if block == nil {
			t.Fatalf("missing %s", selector)
		}
		got := map[string]string{}
		for _, match := range prop.FindAllStringSubmatch(block[1], -1) {
			name, value := match[1], strings.Join(strings.Fields(match[2]), " ")
			got[name] = value
			if _, ok := design[name]; !ok && (i == 1 || strings.HasPrefix(value, "#") || value == "transparent" || strings.HasPrefix(name, "--shadow-")) {
				t.Errorf("%s missing from tokens.json", name)
			}
		}
		for name, values := range design {
			if values[i] == "" || !strings.EqualFold(got[name], values[i]) {
				t.Errorf("%s %s = %q, want %q", selector, name, got[name], values[i])
			}
		}
	}
}

func TestPagesDeclareThemeColorPerScheme(t *testing.T) {
	t.Parallel()
	body := get(t, newTestHandler(), "/").Body.String()
	for _, want := range []string{
		`<meta name="theme-color" content="#08152A" media="(prefers-color-scheme: dark)">`,
		`<meta name="theme-color" content="#F6F8FC" media="(prefers-color-scheme: light)">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home page is missing %s", want)
		}
	}
}

// A development build has no asset version: URLs carry no ?v= and nothing is
// cached as immutable, so edits show up on reload.
func TestDevelopmentAssetsAreNotVersioned(t *testing.T) {
	t.Parallel()
	var cfg config.Config
	handler := New(cfg, slog.New(slog.DiscardHandler), metrics.New(), "../../static", "")

	body := get(t, handler, "/").Body.String()
	if !strings.Contains(body, `href="/static/styles.css"`) || !strings.Contains(body, `src="/static/nocturne.js"`) {
		t.Error("development pages should link CSS and JS without ?v=")
	}

	for _, path := range []string{"/static/styles.css", "/static/styles.css?v=", "/static/nocturne.js"} {
		rr := get(t, handler, path)
		if got := rr.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("%s Cache-Control = %q, want no-cache", path, got)
		}
	}
}
