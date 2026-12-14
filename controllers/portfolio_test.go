package controllers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/DryWaters/bitofbytes/models"
	"github.com/DryWaters/bitofbytes/templates"
	"github.com/DryWaters/bitofbytes/views"
)

func TestHomepageEscapesProjectContent(t *testing.T) {
	t.Parallel()
	page := views.Must(views.ParseFS("", templates.FS, "home/index.gohtml", "base.gohtml"))
	portfolio := Portfolio{
		Projects: []models.Project{{
			Slug:            "example",
			Name:            `A "quoted" <b>project</b>`,
			Notes:           `Most recent work added <script>alert("unsafe")</script> & more.`,
			LastUpdate:      "September 6, 2026",
			FirstCommitDate: "2026-01-02",
		}},
		Templates: PortfolioTemplates{Home: page},
		Now:       fixedNow,
	}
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

func keyboardPortfolio(t *testing.T, projects []models.Project) Portfolio {
	t.Helper()
	fsys := fstest.MapFS{
		"home/index.tmpl": {Data: []byte(
			`{{ range .Keys }}[{{ .Slug }} {{ .Note }}]{{ end }}` +
				`|{{ range .BlackKeys }}{{ .Pos }}{{ end }}` +
				`|{{ range .Updates }}{{ .Slug }} {{ end }}` +
				`|{{ .KeyCount }} {{ .RecentCount }}`)},
	}
	return Portfolio{
		Projects:  projects,
		Templates: PortfolioTemplates{Home: views.Must(views.ParseFS("", fsys, "home/index.tmpl"))},
		Now:       fixedNow,
	}
}

func TestHomeKeyboardOrdersByStart(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	keyboardPortfolio(t, sampleProjects()).Home(rr, httptest.NewRequest(http.MethodGet, "/", nil))

	want := "[site C4][dined D4][noted E4][carma F4]" +
		"|12" +
		"|site dined carma " +
		"|Four 2"
	if got := rr.Body.String(); got != want {
		t.Fatalf("home data =\n%q\nwant\n%q", got, want)
	}
}

// The changelog count is updates, not projects: a project's previous updates
// inside the window count too.
func TestHomeCountsEveryRecentUpdate(t *testing.T) {
	t.Parallel()
	projects := []models.Project{
		{Slug: "carma", LastUpdate: "September 20, 2026", PreviousUpdates: []models.ProjectUpdate{
			{Date: "September 1, 2026"},
			{Date: "August 1, 2026"},
		}},
		{Slug: "noted", LastUpdate: "September 6, 2026"},
	}
	rr := httptest.NewRecorder()
	keyboardPortfolio(t, projects).Home(rr, httptest.NewRequest(http.MethodGet, "/", nil))

	// August 1 is outside the 30 days before fixedNow.
	if got := rr.Body.String(); !strings.HasSuffix(got, "|Two 3") {
		t.Fatalf("home data = %q, want 3 recent updates", got)
	}
}

func TestHomeFeaturesNewestScreenshotOtherThanThisSite(t *testing.T) {
	t.Parallel()
	shot := []models.ProjectScreenshot{{Path: "/static/shot.png", Alt: "A screenshot"}}
	projects := []models.Project{
		{Slug: "bitofbytes", FirstCommitDate: "2024-06-29", LastUpdate: "September 24, 2026", Screenshots: shot},
		{Slug: "bare", FirstCommitDate: "2026-08-01", LastUpdate: "September 20, 2026"},
		{Slug: "dined", FirstCommitDate: "2026-05-10", LastUpdate: "September 6, 2026", Screenshots: shot},
		{Slug: "noted", FirstCommitDate: "2026-07-13", LastUpdate: "July 26, 2026", Screenshots: shot},
		{Slug: "carma", FirstCommitDate: "2026-07-31", LastUpdate: "July 3, 2026", Screenshots: shot},
	}
	fsys := fstest.MapFS{"home/index.tmpl": {Data: []byte(
		`{{ if .HasFeatured }}{{ .Featured.Slug }}{{ end }}|{{ range .Updates }}{{ .Slug }} {{ end }}|{{ .RecentLabel }}`)}}
	portfolio := Portfolio{
		Projects:  projects,
		Templates: PortfolioTemplates{Home: views.Must(views.ParseFS("", fsys, "home/index.tmpl"))},
		Now:       fixedNow,
	}

	rr := httptest.NewRecorder()
	portfolio.Home(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	// bitofbytes is skipped as the feature but stays in the ledger; bare has
	// no screenshot; the ledger leaves out the featured dined.
	if got, want := rr.Body.String(), "dined|bitofbytes bare noted |3 updates"; got != want {
		t.Fatalf("home data = %q, want %q", got, want)
	}

	portfolio.Projects = projects[:2]
	rr = httptest.NewRecorder()
	portfolio.Home(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if got, want := rr.Body.String(), "|bitofbytes bare |2 updates"; got != want {
		t.Fatalf("home data without a feature = %q, want %q", got, want)
	}

	portfolio.Projects = projects[4:]
	rr = httptest.NewRecorder()
	portfolio.Home(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if got, want := rr.Body.String(), "carma||0 updates"; got != want {
		t.Fatalf("home data with only a feature = %q, want %q", got, want)
	}
}

func TestHomeKeyboardHoldsOneOctaveOfTheMostRecentlyUpdated(t *testing.T) {
	t.Parallel()
	var projects []models.Project
	for i := range 10 {
		projects = append(projects, models.Project{
			Slug:            string(rune('a' + i)),
			FirstCommitDate: fmt.Sprintf("2025-01-%02d", 10-i),
			LastUpdate:      time.Date(2026, time.January, 1+i, 0, 0, 0, 0, time.UTC).Format("January 2, 2006"),
		})
	}
	rr := httptest.NewRecorder()
	keyboardPortfolio(t, projects).Home(rr, httptest.NewRequest(http.MethodGet, "/", nil))

	keys, _, _ := strings.Cut(rr.Body.String(), "|")
	// a and b were updated least recently, so they drop off; the rest play in start order.
	if want := "[j C4][i D4][h E4][g F4][f G4][e A4][d B4][c C5]"; keys != want {
		t.Fatalf("keys = %q, want %q", keys, want)
	}
}

func TestSingleProjectWithoutScreenshotsOrLiveSite(t *testing.T) {
	t.Parallel()
	page := views.Must(views.ParseFS("", templates.FS, "projects/detail.gohtml", "base.gohtml"))
	portfolio := Portfolio{
		Projects: []models.Project{{
			Slug:            "bare",
			Name:            "Bare",
			RepoURL:         "https://github.com/bitofbytes-io/bare",
			Notes:           "Most recent work shipped the first version.",
			LastUpdate:      "September 6, 2026",
			FirstCommitDate: "2026-09-01",
		}},
		Templates: PortfolioTemplates{ProjectDetail: page},
		Now:       fixedNow,
	}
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
	for _, unwanted := range []string{`nc-hero-shot`, `Screenshots`, `Open live site`, `nc-pager`} {
		if strings.Contains(body, unwanted) {
			t.Errorf("unexpected %q on the single project page", unwanted)
		}
	}
}
