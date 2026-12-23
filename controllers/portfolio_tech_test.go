package controllers

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/DryWaters/bitofbytes/models"
	"github.com/DryWaters/bitofbytes/templates"
	"github.com/DryWaters/bitofbytes/views"
)

// Declaration order differs from both sort orders.
func sampleProjects() []models.Project {
	return []models.Project{
		{
			Slug: "noted", Name: "Noted",
			FirstCommitDate: models.Date(2026, 7, 13),
			Updates:         []models.ProjectUpdate{{Date: models.Date(2026, 7, 26)}},
			Tech:            []string{"Go", "PostgreSQL"},
		},
		{
			Slug: "carma", Name: "Carma",
			FirstCommitDate: models.Date(2026, 7, 31),
			Updates:         []models.ProjectUpdate{{Date: models.Date(2026, 8, 3)}},
			Tech:            []string{"Go", "HTMX", "Google OIDC"},
		},
		{
			Slug: "site", Name: "Site",
			FirstCommitDate: models.Date(2024, 6, 29),
			Updates:         []models.ProjectUpdate{{Date: models.Date(2026, 9, 14)}},
			Tech:            []string{"Go", "Templ"},
		},
		{
			Slug: "dined", Name: "Dined",
			FirstCommitDate: models.Date(2026, 5, 10),
			Updates:         []models.ProjectUpdate{{Date: models.Date(2026, 9, 6)}},
			Tech:            []string{"Go", "htmx"},
		},
	}
}

func projectsIndex(t *testing.T) func(string) string {
	t.Helper()
	page := views.Must(views.ParseFS("", templates.FS, "projects/index.gohtml", "base.gohtml"))
	projects := sampleProjects()
	portfolio := NewPortfolio(projects, PortfolioTemplates{ProjectsIndex: page})
	portfolio.now = fixedNow
	return func(url string) string {
		t.Helper()
		rr := httptest.NewRecorder()
		portfolio.ProjectsIndex(rr, httptest.NewRequest(http.MethodGet, url, nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want %d", url, rr.Code, http.StatusOK)
		}
		if !slices.Equal(slugs(projects), slugs(sampleProjects())) {
			t.Fatalf("%s reordered the portfolio's projects", url)
		}
		return rr.Body.String()
	}
}

// projectRow matches a row's title heading, capturing the slug, project name and the
// rest of the heading, where the badge sits. Whitespace between the tags is
// allowed, so reformatting the template does not change what it matches.
var projectRow = regexp.MustCompile(`(?s)<h2 class="nc-row__title">\s*<a href="/projects/([^"]*)">\s*([^<]*?)\s*</a>(.*?)</h2>`)

// projectRows lists names in display order, marking recent updates with *.
func projectRows(t *testing.T, body string) string {
	t.Helper()
	var names []string
	for _, m := range projectRow.FindAllStringSubmatch(body, -1) {
		name := m[2]
		if !strings.EqualFold(name, m[1]) {
			t.Errorf("fixture row %q links to %q", name, m[1])
		}
		if strings.Contains(m[3], "Updated recently") {
			name += "*"
		}
		names = append(names, name)
	}
	return strings.Join(names, " ")
}

// The checked-in template keeps each heading on one line, so the reflowed
// markup is covered here rather than by the rendered page.
func TestProjectRowsIgnoresLineBreaks(t *testing.T) {
	t.Parallel()
	const want = "Site* Carma Dined*"
	for _, body := range []string{
		`<h2 class="nc-row__title"><a href="/projects/site">Site</a><span class="nc-badge">Updated recently</span></h2>
<h2 class="nc-row__title"><a href="/projects/carma">Carma</a></h2>
<h2 class="nc-row__title"><a href="/projects/dined">Dined</a><span class="nc-badge">Updated recently</span></h2>`,
		`<h2 class="nc-row__title">
    <a href="/projects/site">
        Site
    </a>
    <span class="nc-badge">Updated recently</span>
</h2>
<h2 class="nc-row__title">
    <a href="/projects/carma">Carma</a>
</h2>
<h2 class="nc-row__title"><a href="/projects/dined">Dined</a>
    <span class="nc-badge">Updated recently</span></h2>`,
	} {
		if got := projectRows(t, body); got != want {
			t.Errorf("projectRows(%q) = %q, want %q", body, got, want)
		}
	}
}

func TestProjectsIndexSortsAndFiltersByTech(t *testing.T) {
	t.Parallel()
	const updated = "Site* Dined* Carma Noted"
	// Reuse one instance so in-place filtering would affect the next request.
	getProjects := projectsIndex(t)
	for _, tt := range []struct{ url, want string }{
		{"/projects", updated},
		{"/projects?sort=unknown", updated},
		{"/projects?sort=newest", "Carma Noted Dined* Site*"},
		{"/projects?tech=HTMX", "Dined* Carma"},
		{"/projects?tech=htmx&sort=newest", "Carma Dined*"},
		{"/projects?sort=newest&tech=%20HtMx%20", "Carma Dined*"},
		{"/projects?tech=Go", updated},
		{"/projects?tech=", updated},
	} {
		body := getProjects(tt.url)
		current := "Recently updated"
		if strings.Contains(tt.url, "sort=newest") {
			current = "Newest first"
		}
		if !strings.Contains(body, `aria-current="true">`+current+`</a>`) {
			t.Errorf("%s does not mark %q as current", tt.url, current)
		}
		if got := projectRows(t, body); got != tt.want {
			t.Errorf("%s lists %q, want %q", tt.url, got, tt.want)
		}
	}
}

func TestProjectsIndexTechFilterKeepsSortAndLinks(t *testing.T) {
	t.Parallel()
	getProjects := projectsIndex(t)
	body := getProjects("/projects?tech=htmx&sort=newest")

	for _, want := range []string{
		`Projects · 2 of 4`,
		// The pill spells the technology as the first project that lists it does.
		`<p class="nc-filter__text">Technology <b>HTMX</b></p>`,
		`<a class="nc-filter__clear" href="/projects?sort=newest"`,
		// Sorting keeps the filter and filtering keeps the sort.
		`<a href="/projects?tech=HTMX">Recently updated</a>`,
		`<a href="/projects?sort=newest&amp;tech=HTMX" aria-current="true">Newest first</a>`,
		`<a class="nc-chip" href="/projects?sort=newest&amp;tech=Google&#43;OIDC">Google OIDC</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(body, "nc-empty") {
		t.Error("a filter with matches rendered the empty state")
	}
}

func TestProjectsIndexWithoutFilterHasNoPill(t *testing.T) {
	t.Parallel()
	getProjects := projectsIndex(t)
	body := getProjects("/projects")

	for _, want := range []string{
		`Projects · 4<`,
		`<a href="/projects" aria-current="true">Recently updated</a>`,
		`<a href="/projects?sort=newest">Newest first</a>`,
		`<a class="nc-chip" href="/projects?tech=Go">Go</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(body, "nc-filter") {
		t.Error("rendered a filter pill without a filter")
	}
}

func TestProjectsIndexUnknownTechShowsEmptyState(t *testing.T) {
	t.Parallel()
	getProjects := projectsIndex(t)
	body := getProjects(`/projects?tech=<b>Rust</b>&sort=newest`)

	if got := projectRows(t, body); got != "" {
		t.Errorf("unknown technology lists %v, want none", got)
	}
	for _, want := range []string{
		`Projects · 0 of 4`,
		`No projects use &lt;b&gt;Rust&lt;/b&gt; yet.`,
		`<a href="/projects?sort=newest">See all projects</a>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(body, "<b>Rust</b>") {
		t.Error("technology from the query string was not escaped")
	}
}
