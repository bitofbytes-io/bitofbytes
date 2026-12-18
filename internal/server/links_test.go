package server

import (
	"html"
	"mime"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/DryWaters/bitofbytes/models"
)

var (
	internalRef = regexp.MustCompile(`\s(?:href|src)\s*=\s*(?:"(/[^"]*)"|'(/[^']*)')`)
	// An unterminated comment runs to the end of the document, as in a browser.
	htmlComment = regexp.MustCompile(`(?s)<!--.*?(?:-->|$)`)
)

// internalLinks returns the site-internal targets a page's href and src
// attributes point at. Links inside HTML comments are ignored, as are
// protocol-relative and external URLs; fragments are dropped, as a browser
// never sends them.
func internalLinks(body string) []string {
	var links []string
	body = htmlComment.ReplaceAllString(body, "")
	for _, m := range internalRef.FindAllStringSubmatch(body, -1) {
		ref := html.UnescapeString(m[1] + m[2])
		if strings.HasPrefix(ref, "//") {
			continue
		}
		ref, _, _ = strings.Cut(ref, "#")
		links = append(links, ref)
	}
	return links
}

// Every internal link and asset reachable from the site's pages resolves to a
// 200, so a renamed screenshot or a dropped route fails here rather than as a
// broken image in production. Pages it finds along the way are crawled too.
func TestEveryInternalLinkAndAssetResolves(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()

	queue := pagePaths()
	// Seed pages are queued even if no other page links to them.
	from := map[string]string{}
	for _, page := range queue {
		from[page] = ""
	}
	mediaTypes := map[string]string{}
	for len(queue) > 0 {
		target := queue[0]
		queue = queue[1:]

		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, target, nil))
		if rr.Code != http.StatusOK || rr.Body.Len() == 0 {
			t.Errorf("%s (linked from %q) status = %d, %d bytes", target, from[target], rr.Code, rr.Body.Len())
			continue
		}
		if strings.HasPrefix(target, "/static/") {
			path, query, _ := strings.Cut(target, "?")
			if (strings.HasSuffix(path, ".css") || strings.HasSuffix(path, ".js")) && query != "v="+testAssetVersion {
				t.Errorf("%s links to %s without ?v=%s", from[target], target, testAssetVersion)
			}
		}
		mediaType, _, _ := mime.ParseMediaType(rr.Header().Get("Content-Type"))
		mediaTypes[target] = mediaType
		if mediaType != "text/html" {
			continue
		}
		for _, link := range internalLinks(rr.Body.String()) {
			if _, queued := from[link]; !queued {
				queue = append(queue, link)
			}
			from[link] = target
		}
	}

	for _, want := range []string{
		"/feed.xml", "/projects/carma", "/projects/carma/feed.xml",
		"/static/daniel-waters-resume.pdf", "/static/piano/credits.txt",
		"/static/styles.css?v=" + testAssetVersion,
		"/static/nocturne.js?v=" + testAssetVersion,
		"/static/screenshot-viewer.js?v=" + testAssetVersion,
	} {
		if from[want] == "" {
			t.Errorf("no page links to %s", want)
		}
	}

	// Check every catalogue screenshot against the responses from the crawl.
	shots := 0
	for _, project := range models.Projects() {
		for _, shot := range project.Screenshots {
			if shot.Path == "" {
				continue
			}
			shots++
			if !strings.HasSuffix(shot.Path, ".webp") || mediaTypes[shot.Path] != "image/webp" {
				t.Errorf("%s: expected a linked .webp served as image/webp, got %q", shot.Path, mediaTypes[shot.Path])
			}
		}
	}
	if shots == 0 {
		t.Fatal("no project screenshots in the catalogue")
	}
	t.Logf("checked %d internal targets including %d screenshots", len(mediaTypes), shots)
}

func TestInternalLinksIgnoresHTMLComments(t *testing.T) {
	t.Parallel()

	body := `<a href="/a">a</a><!-- <a href="/gone">g</a> -->` +
		`<!--
		<img src="/also-gone.webp">
		--><a href="/b">b</a><!-- unterminated <a href="/never">n</a>`
	got := strings.Join(internalLinks(body), " ")
	if want := "/a /b"; got != want {
		t.Errorf("internalLinks = %q, want %q", got, want)
	}
}

func TestInternalLinksIgnoresExternalAndFragmentOnlyTargets(t *testing.T) {
	t.Parallel()

	body := `<a href="/projects?a=1&amp;b=2">x</a><a href="/#contact">c</a>` +
		`<a href="#top">t</a><a href="//cdn.example/x.js">p</a>` +
		`<a href="https://example.com/x">e</a><a href="mailto:a@b.c">m</a>` +
		`<img src="/static/projects/a.webp"><a href='/projects'>q</a>` +
		`<img data-src="/static/lazy.webp"><a data-href="/nope">d</a>`
	got := strings.Join(internalLinks(body), " ")
	if want := "/projects?a=1&b=2 / /static/projects/a.webp /projects"; got != want {
		t.Errorf("internalLinks = %q, want %q", got, want)
	}
}
