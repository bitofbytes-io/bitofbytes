package server

import (
	"encoding/json"
	"encoding/xml"
	"html"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DryWaters/bitofbytes/models"
)

var (
	titlePattern  = regexp.MustCompile(`<title>([^<]*)</title>`)
	jsonLDPattern = regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`)
)

func metaContent(t *testing.T, body, attr, name string) string {
	t.Helper()
	m := regexp.MustCompile(`<meta ` + attr + `="` + regexp.QuoteMeta(name) + `" content="([^"]*)">`).FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("missing <meta %s=%q>", attr, name)
	}
	return html.UnescapeString(m[1])
}

func TestRenderedPages(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()
	titles := map[string]string{}
	for _, page := range pagePaths() {
		t.Run(page, func(t *testing.T) {
			rr := get(t, handler, page)
			body := rr.Body.String()
			if strings.Contains(body, "style=") || strings.Contains(body, "<style") {
				t.Error("inline style blocked by CSP")
			}
			if strings.Contains(body, "/static/nocturne.js") != (page == "/") {
				t.Error("keyboard script should load only on Home")
			}
			if strings.Contains(body, "/static/screenshot-viewer.js") != strings.Contains(body, "data-nc-shots") {
				t.Error("viewer script should load exactly on pages with galleries")
			}
			for _, want := range []string{
				`<link rel="alternate" type="application/atom+xml" title="BitOfBytes project updates" href="/feed.xml">`,
				`<a href="/feed.xml" type="application/atom+xml">Subscribe</a>`,
			} {
				if !strings.Contains(body, want) {
					t.Errorf("missing %s", want)
				}
			}
			t.Run("JSON-LD", func(t *testing.T) { checkJSONLD(t, page, body) })
			checkMetadata(t, page, body, rr.Header(), titles)
		})
	}
}

func checkMetadata(t *testing.T, page, body string, headers http.Header, titles map[string]string) {
	t.Helper()
	if got := headers.Get("Content-Type"); got != "text/html" {
		t.Errorf("%s Content-Type = %q, want text/html", page, got)
	}
	if strings.Contains(body, "noindex") || strings.Contains(headers.Get("X-Robots-Tag"), "noindex") {
		t.Errorf("%s is noindex", page)
	}
	path, _, filtered := strings.Cut(page, "?")
	canonical := "https://bitofbytes.io" + path
	if tag := `<link rel="canonical" href="` + canonical + `">`; !strings.Contains(body, tag) {
		t.Errorf("%s missing %s", page, tag)
	}
	if got := metaContent(t, body, "property", "og:url"); got != canonical {
		t.Errorf("%s og:url = %q, want %q", page, got, canonical)
	}

	m := titlePattern.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("%s has no <title>", page)
	}
	title := html.UnescapeString(m[1])
	if title == "" {
		t.Errorf("%s has an empty title", page)
	}
	if !filtered {
		if other, ok := titles[title]; ok {
			t.Errorf("%s and %s share the title %q", page, other, title)
		}
		titles[title] = page
	}

	description := metaContent(t, body, "name", "description")
	if description == "" {
		t.Errorf("%s has an empty description", page)
	}
	if got := metaContent(t, body, "property", "og:title"); got != title {
		t.Errorf("%s og:title = %q, want %q", page, got, title)
	}
	if got := metaContent(t, body, "property", "og:description"); got != description {
		t.Errorf("%s og:description = %q, want %q", page, got, description)
	}
	if got := metaContent(t, body, "name", "twitter:title"); got != title {
		t.Errorf("%s twitter:title = %q, want %q", page, got, title)
	}
	for _, image := range []string{metaContent(t, body, "property", "og:image"), metaContent(t, body, "name", "twitter:image")} {
		if !strings.HasPrefix(image, "https://bitofbytes.io/static/") {
			t.Errorf("%s image %q is not an absolute site URL", page, image)
		}
	}
	if card := metaContent(t, body, "name", "twitter:card"); card != "summary" && card != "summary_large_image" {
		t.Errorf("%s twitter:card = %q", page, card)
	}
}

func checkProjectMetadata(t *testing.T, project models.Project, body string) {
	t.Helper()
	if m := titlePattern.FindStringSubmatch(body); m == nil || html.UnescapeString(m[1]) != project.Name+" | BitOfBytes" {
		t.Errorf("%s title = %v, want %q", project.Slug, m, project.Name+" | BitOfBytes")
	}
	if got := metaContent(t, body, "name", "description"); got != project.Tagline {
		t.Errorf("%s description = %q, want %q", project.Slug, got, project.Tagline)
	}
	if thumb := project.Thumbnail().Path; thumb != "" {
		if got, want := metaContent(t, body, "property", "og:image"), "https://bitofbytes.io"+thumb; got != want {
			t.Errorf("%s og:image = %q, want %q", project.Slug, got, want)
		}
		if got := metaContent(t, body, "name", "twitter:card"); got != "summary_large_image" {
			t.Errorf("%s twitter:card = %q, want summary_large_image", project.Slug, got)
		}
	}
}

func checkJSONLD(t *testing.T, page, body string) {
	t.Helper()
	blocks := jsonLDPattern.FindAllStringSubmatch(body, -1)
	var wantType string
	switch {
	case page == "/":
		wantType = "Person"
	case strings.HasPrefix(page, "/projects/"):
		wantType = "SoftwareApplication"
	default:
		if len(blocks) != 0 {
			t.Errorf("got %d JSON-LD blocks, want none", len(blocks))
		}
		return
	}
	if len(blocks) != 1 {
		t.Fatalf("%s has %d JSON-LD blocks, want 1", page, len(blocks))
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(blocks[0][1]), &data); err != nil {
		t.Fatalf("%s JSON-LD is not valid JSON: %v\n%s", page, err, blocks[0][1])
	}
	if data["@context"] != "https://schema.org" || data["@type"] != wantType {
		t.Errorf("%s JSON-LD @context/@type = %v/%v, want https://schema.org/%s", page, data["@context"], data["@type"], wantType)
	}
}

func TestRobotsTxtPointsAtSitemap(t *testing.T) {
	t.Parallel()

	rr := get(t, newTestHandler(), "/robots.txt")
	if got := rr.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Errorf("Content-Type = %q, want text/plain", got)
	}
	body := rr.Body.String()
	for _, want := range []string{"User-agent: *", "Sitemap: https://bitofbytes.io/sitemap.xml"} {
		if !strings.Contains(body, want) {
			t.Errorf("robots.txt missing %q", want)
		}
	}
	if strings.Contains(body, "Disallow: /\n") {
		t.Error("robots.txt disallows the whole site")
	}
}

func TestSitemapListsEveryPage(t *testing.T) {
	t.Parallel()

	rr := get(t, newTestHandler(), "/sitemap.xml")
	if got := rr.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/xml") {
		t.Errorf("Content-Type = %q, want application/xml", got)
	}

	var set struct {
		XMLName xml.Name `xml:"urlset"`
		XMLNS   string   `xml:"xmlns,attr"`
		URLs    []struct {
			Loc     string `xml:"loc"`
			LastMod string `xml:"lastmod"`
		} `xml:"url"`
	}
	if err := xml.Unmarshal(rr.Body.Bytes(), &set); err != nil {
		t.Fatalf("sitemap is not valid XML: %v", err)
	}
	if set.XMLNS != "http://www.sitemaps.org/schemas/sitemap/0.9" {
		t.Errorf("sitemap namespace = %q", set.XMLNS)
	}

	got := map[string]string{}
	for _, u := range set.URLs {
		if _, dup := got[u.Loc]; dup {
			t.Errorf("sitemap lists %s twice", u.Loc)
		}
		got[u.Loc] = u.LastMod
	}

	const site = "https://bitofbytes.io"
	want := map[string]string{site + "/": "", site + "/status": ""}
	var latest string
	for _, p := range models.Projects() {
		loc := site + "/projects/" + p.Slug
		date := p.UpdatedOn().Format(time.DateOnly)
		want[loc], want[loc+"/feed.xml"] = date, date
		latest = max(latest, date)
	}
	want[site+"/projects"], want[site+"/updates"] = latest, latest
	if !maps.Equal(got, want) {
		t.Errorf("sitemap dates = %v, want %v", got, want)
	}
}
