package controllers

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/DryWaters/bitofbytes/models"
	"github.com/DryWaters/bitofbytes/templates"
	"github.com/DryWaters/bitofbytes/views"
)

func TestHomepageEscapesProjectContent(t *testing.T) {
	t.Parallel()
	page := views.Must(views.ParseFS("", templates.FS, "home/index.gohtml", "base.gohtml"))
	portfolio := NewPortfolio([]models.Project{{
		Slug:            "example",
		Name:            `A "quoted" <b>project</b>`,
		Updates:         []models.ProjectUpdate{{Date: models.Date(2026, 9, 6), Note: `Added <script>alert("unsafe")</script> & more.`}},
		FirstCommitDate: models.Date(2026, 1, 2),
	}}, PortfolioTemplates{Home: page})
	portfolio.now = fixedNow
	rr := httptest.NewRecorder()
	portfolio.Home(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("Home status = %d", rr.Code)
	}
	body := rr.Body.String()
	for _, want := range []string{
		`A &#34;quoted&#34; &lt;b&gt;project&lt;/b&gt;`,
		`Added &lt;script&gt;alert(&#34;unsafe&#34;)&lt;/script&gt; &amp; more.`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing safely escaped project content %q", want)
		}
	}
	if strings.Contains(body, `<script>alert(`) || strings.Contains(body, `<b>project`) {
		t.Error("project content was not escaped")
	}
}

func fixedNow() time.Time { return time.Date(2026, time.September, 24, 12, 0, 0, 0, time.UTC) }

func slugs(projects []models.Project) []string {
	var result []string
	for _, p := range projects {
		result = append(result, p.Slug)
	}
	return result
}

func TestSelectedProjects(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		recent []models.Project
		want   []string
	}{
		{models.SortByLastUpdate(sampleProjects()), []string{"noted", "carma", "dined", "site"}},
		{[]models.Project{{Slug: "a"}, {Slug: "b"}, {Slug: "c"}, {Slug: "d"}, {Slug: "e"}}, []string{"a", "b", "c", "d"}},
	} {
		if got := slugs(selectedProjects(tt.recent)); !slices.Equal(got, tt.want) {
			t.Errorf("selected = %v, want %v", got, tt.want)
		}
	}
}

func TestHomeChangelog(t *testing.T) {
	t.Parallel()
	page := views.Must(views.ParseFS("", templates.FS, "home/index.gohtml", "base.gohtml"))
	projects := []models.Project{
		{Slug: "older", Updates: []models.ProjectUpdate{{Date: models.Date(2026, 8, 1)}}},
		{Slug: "noted", Updates: []models.ProjectUpdate{{Date: models.Date(2026, 9, 6)}}},
		{Slug: "carma", Updates: []models.ProjectUpdate{
			{Date: models.Date(2026, 9, 20)},
			{Date: models.Date(2026, 9, 1)},
			{Date: models.Date(2026, 8, 1)},
		}},
	}
	for _, tc := range []struct {
		n     int
		label string
	}{
		{1, "Changelog"},
		{2, "Changelog · 1 update in the last 30 days"},
		{3, "Changelog · 3 updates in the last 30 days"},
	} {
		p := NewPortfolio(projects[:tc.n], PortfolioTemplates{Home: page})
		p.now = fixedNow
		rr := httptest.NewRecorder()
		p.Home(rr, httptest.NewRequest(http.MethodGet, "/", nil))
		if !strings.Contains(rr.Body.String(), `<p class="nc-eyebrow">`+tc.label+`</p>`) {
			t.Errorf("%d projects: missing %q", tc.n, tc.label)
		}
	}
}

func TestLatestUpdates(t *testing.T) {
	t.Parallel()
	shot := []models.ProjectScreenshot{{Path: "/static/shot.webp"}}
	projects := []models.Project{
		{Slug: "bitofbytes", Screenshots: shot}, {Slug: "bare"},
		{Slug: "dined", Screenshots: shot}, {Slug: "noted", Screenshots: shot}, {Slug: "carma", Screenshots: shot},
	}
	for _, tt := range []struct {
		projects []models.Project
		feature  *models.Project
		ledger   []string
	}{
		{projects, &projects[2], []string{"bitofbytes", "bare", "noted"}},
		{projects[:2], nil, []string{"bitofbytes", "bare"}},
		{projects[4:], &projects[4], nil},
		{projects[:1], nil, []string{"bitofbytes"}},
	} {
		feature, ledger := latestUpdates(tt.projects)
		if feature != tt.feature || !slices.Equal(slugs(ledger), tt.ledger) {
			t.Errorf("feature=%v, ledger=%v, want %v and %v", feature, slugs(ledger), tt.feature, tt.ledger)
		}
	}
}

func TestSingleProjectWithoutScreenshotsOrLiveSite(t *testing.T) {
	t.Parallel()
	page := views.Must(views.ParseFS("", templates.FS, "projects/detail.gohtml", "base.gohtml"))
	portfolio := NewPortfolio([]models.Project{{
		Slug:            "bare",
		Name:            "Bare",
		RepoURL:         "https://github.com/bitofbytes-io/bare",
		Updates:         []models.ProjectUpdate{{Date: models.Date(2026, 9, 6), Note: "Shipped the first version."}},
		FirstCommitDate: models.Date(2026, 9, 1),
	}}, PortfolioTemplates{ProjectDetail: page})
	req := httptest.NewRequest(http.MethodGet, "/projects/bare", nil)
	req.SetPathValue("slug", "bare")
	rr := httptest.NewRecorder()
	portfolio.ProjectDetail(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("project detail status = %d", rr.Code)
	}

	body := rr.Body.String()
	for _, want := range []string{
		`nc-detail-hero nc-detail-hero--solo`,
		`<a class="nc-btn nc-btn--primary" href="https://github.com/bitofbytes-io/bare" data-umami-event="repo-click" data-umami-event-project="bare">View on GitHub</a>`,
		`Shipped the first version.`,
		`Sep 1, 2026`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, unwanted := range []string{`nc-hero-shot`, `Screenshots`, `Open live site`, `nc-pager`, `screenshot-viewer.js`, `<dialog`} {
		if strings.Contains(body, unwanted) {
			t.Errorf("unexpected %q on the single project page", unwanted)
		}
	}
}
