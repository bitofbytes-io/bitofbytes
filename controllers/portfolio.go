package controllers

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/DryWaters/bitofbytes/models"
	"github.com/DryWaters/bitofbytes/views"
)

type Portfolio struct {
	Projects   []models.Project
	Activities models.Activities
	// Updates are every project update, newest first, for /updates and the
	// Atom feed.
	Updates   []models.FeedEntry
	Templates PortfolioTemplates
	// Now returns the current time; nil means time.Now. Tests pin it.
	Now func() time.Time
}

type PortfolioTemplates struct {
	Home          views.Page
	ProjectsIndex views.Page
	ProjectDetail views.Page
	UpdatesIndex  views.Page
	NotFound      views.Page
}

// ProjectView is a project plus what depends on the current date.
type ProjectView struct {
	models.Project
	Recent bool
}

// OctaveKey is one white key of the home page keyboard.
type OctaveKey struct {
	ProjectView
	Note string
}

// BlackKey is a decorative black key sitting on white-key boundary Pos.
type BlackKey struct {
	Pos int
}

type HomeData struct {
	views.Meta
	// Featured is the most recently updated project with a screenshot, other
	// than this site itself; HasFeatured is false when there is none.
	Featured    ProjectView
	HasFeatured bool
	// Updates are the most recently updated projects other than Featured,
	// newest first; they may be newer than Featured.
	Updates   []ProjectView
	Keys      []OctaveKey
	BlackKeys []BlackKey
	// KeyCount is the number of keys as a capitalized word ("Eight").
	KeyCount string
	// RecentCount is the number of updates, across all projects, within
	// models.RecentWindow.
	RecentCount int
	// RecentLabel is RecentCount with its noun ("1 update", "6 updates").
	RecentLabel string
	// Activities are the "now" lines.
	Activities models.Activities
}

type ProjectsIndexData struct {
	views.Meta
	Projects []ProjectView
	// Total is the number of projects before the technology filter.
	Total int
	Sort  string
	// Tech is the active technology filter, spelled as the catalogue spells
	// it when any project uses it; empty means no filter.
	Tech string
	// UpdatedHref and NewestHref are the sort links, which keep the
	// technology filter; ClearHref drops the filter and keeps the sort.
	UpdatedHref string
	NewestHref  string
	ClearHref   string
}

// TechHref links to the projects that use tech, keeping the current sort.
func (d ProjectsIndexData) TechHref(tech string) string {
	return projectsHref(d.Sort, tech)
}

type ProjectDetailData struct {
	views.Meta
	Project ProjectView
	// Prev and Next are the neighbours in catalogue order, wrapping at the
	// ends; HasNeighbors is false when there is no other project to link to.
	Prev, Next   models.Project
	HasNeighbors bool
}

type UpdatesIndexData struct {
	views.Meta
	Updates []models.FeedEntry
	// Total is the number of updates before the project filter.
	Total int
	// Project and ProjectName are the active project filter; empty means no
	// filter.
	Project     string
	ProjectName string
	// FeedHref is the Atom feed matching the filter.
	FeedHref string
	// Filters is one chip per project that has updates.
	Filters []UpdateFilter
}

// UpdateFilter is one project chip on the updates page.
type UpdateFilter struct {
	Slug string
	Name string
}

type NotFoundData struct {
	views.Meta
}

const (
	homeUpdateCount = 3
	// siteSlug is this site's own project; Home never features a screenshot
	// of itself.
	siteSlug    = "bitofbytes"
	octaveSize  = 8
	sortUpdated = "updated"
	sortNewest  = "newest"
)

var (
	whiteNotes = []string{"C4", "D4", "E4", "F4", "G4", "A4", "B4", "C5"}
	blackKeys  = []BlackKey{{1}, {2}, {4}, {5}, {6}}
	countWords = []string{"No", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight"}
)

func (p Portfolio) Home(w http.ResponseWriter, r *http.Request) {
	byUpdate := p.views(models.SortByLastUpdate(p.Projects))

	now := p.now()
	recent := 0
	for _, project := range p.Projects {
		for _, update := range project.Updates() {
			if update.Within(now, models.RecentWindow) {
				recent++
			}
		}
	}

	// The keyboard holds one octave: the most recently updated projects,
	// laid out in the order they were started.
	onKeys := byUpdate[:min(len(byUpdate), octaveSize)]
	started := make([]models.Project, len(onKeys))
	for i, project := range onKeys {
		started[i] = project.Project
	}
	keys := make([]OctaveKey, 0, len(onKeys))
	for i, project := range p.views(models.SortByFirstCommit(started)) {
		keys = append(keys, OctaveKey{ProjectView: project, Note: whiteNotes[i]})
	}
	var black []BlackKey
	for _, key := range blackKeys {
		if key.Pos < len(keys) {
			black = append(black, key)
		}
	}

	featured, hasFeatured, updates := latestUpdates(byUpdate)

	p.Templates.Home.Execute(w, r, HomeData{
		Meta:        homeMeta(),
		Featured:    featured,
		HasFeatured: hasFeatured,
		Updates:     updates,
		Keys:        keys,
		BlackKeys:   black,
		KeyCount:    countWords[len(keys)],
		RecentCount: recent,
		RecentLabel: pluralize(recent, "update", "updates"),
		Activities:  p.Activities,
	})
}

// latestUpdates splits projects, most recently updated first, into the
// featured project (the newest one with a screenshot that is not this site)
// and the ledger: the homeUpdateCount newest projects other than the featured
// one, so a project newer than Featured (such as this site) still appears.
func latestUpdates(byUpdate []ProjectView) (featured ProjectView, ok bool, ledger []ProjectView) {
	for _, project := range byUpdate {
		if project.Slug != siteSlug && project.Thumbnail().Path != "" {
			featured, ok = project, true
			break
		}
	}
	for _, project := range byUpdate {
		if len(ledger) == homeUpdateCount {
			break
		}
		if ok && project.Slug == featured.Slug {
			continue
		}
		ledger = append(ledger, project)
	}
	return featured, ok, ledger
}

func pluralize(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func (p Portfolio) ProjectsIndex(w http.ResponseWriter, r *http.Request) {
	sort := sortUpdated
	projects := models.SortByLastUpdate(p.Projects)
	if r.URL.Query().Get("sort") == sortNewest {
		sort = sortNewest
		projects = models.SortByFirstCommit(p.Projects)
		slices.Reverse(projects)
	}

	tech := strings.TrimSpace(r.URL.Query().Get("tech"))
	if tech != "" {
		tech = canonicalTech(p.Projects, tech)
		projects = slices.DeleteFunc(projects, func(project models.Project) bool {
			return !usesTech(project, tech)
		})
	}

	p.Templates.ProjectsIndex.Execute(w, r, ProjectsIndexData{
		Meta:        projectsMeta(),
		Projects:    p.views(projects),
		Total:       len(p.Projects),
		Sort:        sort,
		Tech:        tech,
		UpdatedHref: projectsHref(sortUpdated, tech),
		NewestHref:  projectsHref(sortNewest, tech),
		ClearHref:   projectsHref(sort, ""),
	})
}

// projectsHref is the /projects URL for a sort and technology filter; the
// default sort and an empty tech add no parameter.
func projectsHref(sort, tech string) string {
	query := url.Values{}
	if tech != "" {
		query.Set("tech", tech)
	}
	if sort == sortNewest {
		query.Set("sort", sort)
	}
	if len(query) == 0 {
		return "/projects"
	}
	return "/projects?" + query.Encode()
}

// usesTech reports whether the project lists tech, ignoring case.
func usesTech(project models.Project, tech string) bool {
	return slices.ContainsFunc(project.Tech, func(t string) bool {
		return strings.EqualFold(t, tech)
	})
}

// canonicalTech is tech spelled as the first project that lists it spells it,
// or tech itself when no project does.
func canonicalTech(projects []models.Project, tech string) string {
	for _, project := range projects {
		for _, t := range project.Tech {
			if strings.EqualFold(t, tech) {
				return t
			}
		}
	}
	return tech
}

func (p Portfolio) ProjectDetail(w http.ResponseWriter, r *http.Request) {
	project, ok := p.findProject(r.PathValue("slug"))
	if !ok {
		p.NotFound(w, r)
		return
	}

	prev, next, hasNeighbors := p.neighbors(project.Slug)
	p.Templates.ProjectDetail.Execute(w, r, ProjectDetailData{
		Meta:         projectMeta(project),
		Project:      p.view(project),
		Prev:         prev,
		Next:         next,
		HasNeighbors: hasNeighbors,
	})
}

// neighbors returns the projects before and after slug in p.Projects order,
// wrapping at the ends. ok is false when slug is unknown or the only project.
func (p Portfolio) neighbors(slug string) (prev, next models.Project, ok bool) {
	n := len(p.Projects)
	if n < 2 {
		return models.Project{}, models.Project{}, false
	}
	i := slices.IndexFunc(p.Projects, func(project models.Project) bool { return project.Slug == slug })
	if i < 0 {
		return models.Project{}, models.Project{}, false
	}
	return p.Projects[(i+n-1)%n], p.Projects[(i+1)%n], true
}

// NotFound renders the branded 404 page. It is the catch-all for unmatched
// routes and for unknown project slugs; the page is noindex.
func (p Portfolio) NotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Robots-Tag", "noindex")
	p.Templates.NotFound.ExecuteStatus(w, r, http.StatusNotFound, NotFoundData{
		Meta: views.Meta{
			Title:       "Page not found | " + siteName,
			Description: "That page does not exist.",
			NoIndex:     true,
		},
	})
}

func (p Portfolio) findProject(slug string) (models.Project, bool) {
	for _, project := range p.Projects {
		if project.Slug == slug {
			return project, true
		}
	}

	return models.Project{}, false
}

func (p Portfolio) now() time.Time {
	if p.Now != nil {
		return p.Now()
	}
	return time.Now()
}

func (p Portfolio) view(project models.Project) ProjectView {
	return ProjectView{
		Project: project,
		Recent:  project.UpdatedWithin(p.now(), models.RecentWindow),
	}
}

func (p Portfolio) views(projects []models.Project) []ProjectView {
	out := make([]ProjectView, len(projects))
	for i, project := range projects {
		out[i] = p.view(project)
	}
	return out
}
