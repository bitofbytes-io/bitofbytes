package server

import (
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DryWaters/bitofbytes/internal/config"
	"github.com/DryWaters/bitofbytes/internal/metrics"
	"github.com/DryWaters/bitofbytes/internal/status"
	"github.com/DryWaters/bitofbytes/models"
)

func newTestHandler() http.Handler {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	return New(config.Config{}, logger, metrics.New(), "../../static", testAssetVersion, status.New())
}

const testAssetVersion = "testrev"

func get(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("%s status = %d, want %d", path, rr.Code, http.StatusOK)
	}
	return rr
}

// pagePaths includes each page and representative sort and filter variants.
func pagePaths() []string {
	paths := []string{
		"/", "/status", "/updates", "/updates?project=carma",
		"/projects", "/projects?sort=newest", "/projects?tech=htmx&sort=newest", "/projects?tech=unknown",
	}
	for _, project := range models.Projects() {
		paths = append(paths, "/projects/"+project.Slug)
	}
	return paths
}

// Every route is GET only, so the mux refuses unsafe methods itself.
func TestUnsafeMethodsAreNotAllowed(t *testing.T) {
	t.Parallel()

	handler := newTestHandler()

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		req := httptest.NewRequest(method, "/", nil)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusMethodNotAllowed {
			t.Errorf("cross-site %s status code = %d, want %d", method, rr.Code, http.StatusMethodNotAllowed)
		}
	}
}

// bob has no database or mount, so /ready has no failing dependency and
// always reports ok. Probes are plain GETs.
func TestHealthAndReadyEndpoints(t *testing.T) {
	t.Parallel()

	handler := newTestHandler()

	tests := []struct {
		path            string
		wantBody        string
		wantContentType string
	}{
		{path: "/health", wantBody: "ok", wantContentType: "text/plain"},
		{path: "/healthz", wantBody: "ok", wantContentType: "text/plain"},
		{path: "/ready", wantBody: `{"status":"ok"}`, wantContentType: "application/json"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req.Header.Set("Sec-Fetch-Site", "cross-site")
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)

			if rr.Code != http.StatusOK {
				t.Fatalf("status code = %d, want %d", rr.Code, http.StatusOK)
			}
			if got := rr.Body.String(); got != tt.wantBody {
				t.Errorf("body = %q, want %q", got, tt.wantBody)
			}
			if got := rr.Header().Get("Content-Type"); !strings.HasPrefix(got, tt.wantContentType) {
				t.Errorf("Content-Type = %q, want prefix %q", got, tt.wantContentType)
			}
			if got := rr.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", got)
			}
		})
	}
}

func TestProjectDetailTimelinesShowUpdatesWithoutFirstCommit(t *testing.T) {
	t.Parallel()

	handler := newTestHandler()
	for _, project := range models.Projects() {
		body := get(t, handler, "/projects/"+project.Slug).Body.String()
		if got, want := strings.Count(body, `class="nc-timeline__item`), len(project.TimelineUpdates()); got != want {
			t.Errorf("%s timeline items = %d, want %d", project.Slug, got, want)
		}
		if strings.Contains(body, "First commit.") {
			t.Errorf("%s still shows First commit", project.Slug)
		}
	}
}

func TestProjectPagerWrapsInCatalogueOrder(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()
	projects := models.Projects()
	for i, project := range projects {
		prev := projects[(i+len(projects)-1)%len(projects)]
		next := projects[(i+1)%len(projects)]
		body := html.UnescapeString(get(t, handler, "/projects/"+project.Slug).Body.String())
		for _, want := range []string{
			`<nav class="nc-pager" aria-label="More projects">`,
			`href="/projects/` + prev.Slug + `" rel="prev"><span class="nc-pager__label">Previous project</span><span class="nc-pager__name">` + prev.Name + `</span>`,
			`href="/projects/` + next.Slug + `" rel="next"><span class="nc-pager__label">Next project</span><span class="nc-pager__name">` + next.Name + `</span>`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("/projects/%s missing %q", project.Slug, want)
			}
		}
	}
}

func TestIconRoutesServeStaticFiles(t *testing.T) {
	t.Parallel()

	handler := newTestHandler()

	tests := []struct {
		path            string
		wantContentType string
	}{
		{path: "/favicon.ico", wantContentType: "image/x-icon"},
		{path: "/apple-touch-icon.png", wantContentType: "image/png"},
		{path: "/apple-touch-icon-precomposed.png", wantContentType: "image/png"},
		{path: "/static/favicon.ico", wantContentType: "image/x-icon"},
		{path: "/static/favicon.svg", wantContentType: "image/svg+xml"},
		{path: "/static/favicon-32x32.png", wantContentType: "image/png"},
		{path: "/static/favicon-16x16.png", wantContentType: "image/png"},
		{path: "/static/apple-touch-icon.png", wantContentType: "image/png"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rr := get(t, handler, tt.path)
			contentType := rr.Header().Get("Content-Type")
			contentTypeMatches := strings.HasPrefix(contentType, tt.wantContentType)
			if tt.wantContentType == "image/x-icon" {
				contentTypeMatches = contentTypeMatches || strings.HasPrefix(contentType, "image/vnd.microsoft.icon")
			}
			if !contentTypeMatches {
				t.Errorf("Content-Type = %q, want prefix %q", contentType, tt.wantContentType)
			}
			if rr.Body.Len() == 0 {
				t.Errorf("served an empty body")
			}
		})
	}
}

// Unknown project slugs and unmatched paths both get the styled 404 page:
// the 404 status, site navigation, links home, to projects and to updates,
// and noindex without a canonical URL.
func TestUnknownRoutesRenderBrandedNotFound(t *testing.T) {
	t.Parallel()

	handler := newTestHandler()
	for _, path := range []string{"/projects/nope", "/projects/not-real", "/does-not-exist", "/projects/nope/extra", "/projects/nope/feed.xml"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))

			if rr.Code != http.StatusNotFound {
				t.Fatalf("status code = %d, want %d", rr.Code, http.StatusNotFound)
			}
			if got := rr.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
				t.Errorf("Content-Type = %q, want text/html", got)
			}
			if got := rr.Header().Get("X-Robots-Tag"); got != "noindex" {
				t.Errorf("X-Robots-Tag = %q, want noindex", got)
			}
			body := rr.Body.String()
			for _, want := range []string{
				"<title>Page not found | BitOfBytes</title>",
				`<meta name="robots" content="noindex">`,
				`class="nc-wordmark"`,
				"Page not <span",
				`<a class="nc-btn nc-btn--primary" href="/">Home</a>`,
				`<a class="nc-btn nc-btn--secondary" href="/projects">Projects</a>`,
				`<a class="nc-btn nc-btn--secondary" href="/updates">Updates</a>`,
				"/static/styles.css?v=" + testAssetVersion,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("404 page missing %q", want)
				}
			}
			for _, bad := range []string{`rel="canonical"`, `og:url`, "404 page not found"} {
				if strings.Contains(body, bad) {
					t.Errorf("404 page contains %q", bad)
				}
			}
		})
	}

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodHead, "/does-not-exist", nil))
	if rr.Code != http.StatusNotFound {
		t.Errorf("HEAD unknown path status = %d, want %d", rr.Code, http.StatusNotFound)
	}
}

func TestPortfolioPreservesProjectContentAndScreenshots(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()
	for _, project := range models.Projects() {
		t.Run(project.Slug, func(t *testing.T) {
			body := html.UnescapeString(get(t, handler, "/projects/"+project.Slug).Body.String())
			want := []string{
				`data-route="projects"`, project.Name, project.Tagline, project.RepoURL, project.LiveURL,
				project.UpdatedLong(), project.StartedLong(), project.Notes,
			}
			want = append(want, project.Paragraphs...)
			want = append(want, project.Tech...)
			want = append(want, project.Highlights...)
			if len(project.Screenshots) > 0 {
				want = append(want, `<div class="nc-shots" data-nc-shots>`,
					`<script defer src="/static/screenshot-viewer.js?v=`+testAssetVersion+`"></script>`)
			}
			for _, shot := range project.Screenshots {
				want = append(want, `<figcaption><b>`+shot.Title+`</b><span>`+shot.Note+`</span></figcaption>`)
				if shot.Path != "" {
					// Without JavaScript the image still links to the full-size screenshot.
					want = append(want, `<a href="`+shot.Path+`" data-umami-event="screenshot-click" data-umami-event-project="`+project.Slug+
						`"><img src="`+shot.Path+`" alt="`+shot.Alt+`" loading="lazy"></a>`)
				}
			}
			for _, text := range want {
				if !strings.Contains(body, text) {
					t.Errorf("missing content %q", text)
				}
			}
			if strings.Contains(body, "nocturne.js") {
				t.Error("project detail loads the homepage-only keyboard script")
			}
		})
	}
}

func TestOutboundLinksCarryUmamiEvents(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()

	home := get(t, handler, "/").Body.String()
	for _, want := range []string{
		`data-umami-event="resume-click" data-umami-event-location="home-hero"`,
		`data-umami-event="resume-click" data-umami-event-location="header"`,
		`data-umami-event="resume-click" data-umami-event-location="menu"`,
		`href="mailto:daniel@bitofbytes.io" data-umami-event="email-click" data-umami-event-location="footer"`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home missing %q", want)
		}
	}

	var sawLive bool
	for _, project := range models.Projects() {
		body := get(t, handler, "/projects/"+project.Slug).Body.String()
		prop := `data-umami-event-project="` + project.Slug + `"`
		if want := `data-umami-event="repo-click" ` + prop; !strings.Contains(body, want) {
			t.Errorf("%s missing %q", project.Slug, want)
		}
		if project.LiveURL != "" {
			sawLive = true
			if want := `data-umami-event="live-click" ` + prop; !strings.Contains(body, want) {
				t.Errorf("%s missing %q", project.Slug, want)
			}
		}
	}
	if !sawLive {
		t.Error("portfolio has no live URL to check")
	}
}

func TestHomepageKeyboardAndContact(t *testing.T) {
	t.Parallel()
	body := html.UnescapeString(get(t, newTestHandler(), "/").Body.String())
	for _, want := range []string{
		"Daniel Waters",
		`data-route="home"`,
		`src="/static/nocturne.js?v=` + testAssetVersion + `"`,
		`id="keyboard"`,
		`id="guide"`, `id="phrase"`, `id="shortcuts"`,
		`id="about"`, `id="projects"`,
		`data-nc-sound aria-pressed="true"`,
		`id="contact"`,
		`Say hello.`,
		`href="mailto:daniel@bitofbytes.io"`,
		`href="https://www.linkedin.com/in/daniel-waters/"`,
		`href="https://github.com/bitofbytes-io"`,
		`href="/projects/noted"`,
		`href="/projects/anthology"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing homepage element %q", want)
		}
	}
	if got := strings.Count(body, `data-note="`); got != 25 {
		t.Errorf("expected two octaves plus high C, got %d keys", got)
	}
	for _, slug := range []string{"noted", "carma", "dined", "dejaview"} {
		if !strings.Contains(body, `class="nc-selection" href="/projects/`+slug+`"`) {
			t.Errorf("missing selected project %q", slug)
		}
	}
	if strings.Contains(get(t, newTestHandler(), "/projects").Body.String(), "/static/nocturne.js") {
		t.Error("piano loaded outside Home")
	}
}

func TestProjectIndexSortLinks(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()
	for path, label := range map[string]string{
		"/projects":              "Recently updated",
		"/projects?sort=unknown": "Recently updated",
		"/projects?sort=newest":  "Newest first",
	} {
		body := get(t, handler, path).Body.String()
		if !strings.Contains(body, `aria-current="true">`+label+`</a>`) {
			t.Errorf("%s does not mark %q as current", path, label)
		}
		if strings.Contains(body, "nocturne.js") {
			t.Errorf("%s loads the homepage-only keyboard script", path)
		}
	}
}
