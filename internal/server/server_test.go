package server

import (
	"html"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DryWaters/bitofbytes/internal/config"
	"github.com/DryWaters/bitofbytes/internal/metrics"
	"github.com/DryWaters/bitofbytes/models"
)

func newTestHandler() http.Handler {
	logger := slog.New(slog.DiscardHandler)

	return New(config.Config{}, logger, metrics.New(), "../../static", testAssetVersion)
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

// Keep dates, destinations and notes paired in each row, in display order.
func timelineRows(t *testing.T, body string, count int) []string {
	t.Helper()
	rows := strings.Split(body, `<li class="nc-timeline__item`)[1:]
	if len(rows) != count {
		t.Fatalf("got %d timeline rows, want %d", len(rows), count)
	}
	for i, row := range rows {
		rows[i], _, _ = strings.Cut(row, "</li>")
		if strings.Contains(rows[i], "nc-timeline__item--latest") != (i == 0) {
			t.Errorf("only the first row should be marked latest, check row %d", i)
		}
	}
	return rows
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
	for _, path := range []string{"/projects/nope", "/does-not-exist", "/projects/nope/extra", "/projects/nope/feed.xml"} {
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

func TestProjectDetails(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()
	projects := models.Projects()
	for i, project := range projects {
		t.Run(project.Slug, func(t *testing.T) {
			raw := get(t, handler, "/projects/"+project.Slug).Body.String()
			t.Run("metadata", func(t *testing.T) { checkProjectMetadata(t, project, raw) })
			body := html.UnescapeString(raw)
			t.Run("timeline", func(t *testing.T) {
				updates := project.TimelineUpdates()
				rows := timelineRows(t, body, len(updates))
				for i, update := range updates {
					if !strings.Contains(rows[i], `class="nc-timeline__date">`+update.Date.Format("Jan 2, 2006")) ||
						!strings.Contains(rows[i], `class="nc-timeline__text">`+update.Note+`</span>`) {
						t.Errorf("row %d missing %s %q", i, update.Date, update.Note)
					}
				}
				if strings.Contains(body, "First commit.") {
					t.Error("timeline still shows First commit")
				}
			})
			prev := projects[(i+len(projects)-1)%len(projects)]
			next := projects[(i+1)%len(projects)]
			prop := ` data-umami-event-project="` + project.Slug + `"`
			want := []string{
				`data-route="projects"`, project.Name, project.Tagline, project.LatestUpdate().DateLong(), project.StartedLong(),
				`href="` + project.RepoURL + `" data-umami-event="repo-click"` + prop,
				`href="` + project.LiveURL + `" data-umami-event="live-click"` + prop,
				`href="/projects/` + project.Slug + `/feed.xml" type="application/atom+xml">Atom feed`,
				`href="/updates?project=` + project.Slug + `">All ` + project.Name + ` updates`,
				`<nav class="nc-pager" aria-label="More projects">`,
				`href="/projects/` + prev.Slug + `" rel="prev"><span class="nc-pager__label">Previous project</span><span class="nc-pager__name">` + prev.Name + `</span>`,
				`href="/projects/` + next.Slug + `" rel="next"><span class="nc-pager__label">Next project</span><span class="nc-pager__name">` + next.Name + `</span>`,
			}
			want = append(want, project.Paragraphs...)
			want = append(want, project.Tech...)
			want = append(want, project.Highlights...)
			if len(project.Screenshots) > 0 {
				want = append(want, `<div class="nc-shots" data-nc-shots>`, `<dialog class="nc-viewer"`)
			}
			if project.Slug == "noted" {
				want = append(want, `class="nc-hero-shot" src="/static/projects/noted/local-reader-ipad.webp"`,
					`property="og:image" content="https://bitofbytes.io/static/projects/noted/local-library.webp"`)
			}
			for _, shot := range project.Screenshots {
				want = append(want, `<figcaption><b>`+shot.Title+`</b><span>`+shot.Note+`</span></figcaption>`,
					`<a href="`+shot.Path+`" data-umami-event="screenshot-click"`+prop+
						`><img src="`+shot.Path+`" alt="`+shot.Alt+`" loading="lazy"></a>`)
			}
			for _, text := range want {
				if !strings.Contains(body, text) {
					t.Errorf("missing content %q", text)
				}
			}
		})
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
		`data-umami-event="resume-click" data-umami-event-location="home-hero"`,
		`data-umami-event="resume-click" data-umami-event-location="header"`,
		`data-umami-event="resume-click" data-umami-event-location="menu"`,
		`href="mailto:daniel@bitofbytes.io" data-umami-event="email-click" data-umami-event-location="footer"`,
		`href="/updates">See all updates`,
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
}
