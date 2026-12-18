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

// Portfolio owns read-only views of the same catalogue for all page and feed handlers.
type Portfolio struct {
	projects  []models.Project
	byUpdate  []models.Project
	updates   []models.FeedEntry
	byProject map[string][]models.FeedEntry
	filters   []UpdateFilter
	templates PortfolioTemplates
	now       func() time.Time
}

// NewPortfolio builds the sorted views once. Callers must leave the catalogue unchanged.
func NewPortfolio(projects []models.Project, pages PortfolioTemplates) *Portfolio {
	projects = models.ByFirstCommit(projects)
	p := &Portfolio{
		projects:  projects,
		byUpdate:  models.SortByLastUpdate(projects),
		updates:   models.UpdatesOf(projects),
		byProject: make(map[string][]models.FeedEntry),
		templates: pages,
		now:       time.Now,
	}
	for _, e := range p.updates {
		p.byProject[e.Slug] = append(p.byProject[e.Slug], e)
	}
	for _, project := range projects {
		if len(p.byProject[project.Slug]) > 0 {
			p.filters = append(p.filters, UpdateFilter{Slug: project.Slug, Name: project.Name})
		}
	}
	return p
}

type PortfolioTemplates struct {
	Home          views.Page
	ProjectsIndex views.Page
	ProjectDetail views.Page
	UpdatesIndex  views.Page
	NotFound      views.Page
}

type HomeData struct {
	views.Meta
	Featured *models.Project
	// Updates are the most recently updated projects other than Featured,
	// newest first; they may be newer than Featured.
	Updates  []models.Project
	Selected []models.Project
	Total    int
	// RecentLabel is empty when no updates fall within the rolling window.
	RecentLabel string
	Activities  models.Activities
}

type ProjectsIndexData struct {
	views.Meta
	Projects []models.Project
	now      time.Time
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

// Recent reports whether the project gets the "Updated recently" badge.
func (d ProjectsIndexData) Recent(project models.Project) bool {
	return project.UpdatedWithin(d.now, models.RecentWindow)
}

// TechHref links to the projects that use tech, keeping the current sort.
func (d ProjectsIndexData) TechHref(tech string) string {
	return projectsHref(d.Sort, tech)
}

type ProjectDetailData struct {
	views.Meta
	Project    models.Project
	Prev, Next *models.Project
}

type UpdatesIndexData struct {
	views.Meta
	Updates []models.FeedEntry
	// Total is the number of updates before the project filter.
	Total   int
	Project *UpdateFilter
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
	siteSlug = "bitofbytes"

	sortUpdated = "updated"
	sortNewest  = "newest"
)

// Keep the editorial order stable when projects receive updates. A smaller
// catalogue can use recent projects in place of unavailable selections.
func selectedProjects(byUpdate []models.Project) []models.Project {
	order := []string{"noted", "carma", "dined", "dejaview"}
	selected := make([]models.Project, 0, len(order))
	for _, slug := range order {
		for _, project := range byUpdate {
			if project.Slug == slug {
				selected = append(selected, project)
				break
			}
		}
	}
	for _, project := range byUpdate {
		if len(selected) == len(order) {
			break
		}
		if !slices.Contains(order, project.Slug) {
			selected = append(selected, project)
		}
	}
	return selected
}

func (p *Portfolio) Home(w http.ResponseWriter, r *http.Request) {
	featured, ledger := latestUpdates(p.byUpdate)
	p.templates.Home.Execute(w, r, HomeData{
		Meta:        homeMeta(),
		Featured:    featured,
		Updates:     ledger,
		Selected:    selectedProjects(p.byUpdate),
		Total:       len(p.projects),
		RecentLabel: p.recentLabel(p.now()),
		Activities:  models.CurrentActivities(),
	})
}

func (p *Portfolio) recentLabel(now time.Time) string {
	n := 0
	for _, update := range p.updates {
		if update.Within(now, models.RecentWindow) {
			n++
		}
	}
	switch n {
	case 0:
		return ""
	case 1:
		return "1 update"
	default:
		return strconv.Itoa(n) + " updates"
	}
}

// latestUpdates splits projects, most recently updated first, into the
// featured project (the newest one with a screenshot that is not this site)
// and the ledger: the homeUpdateCount newest projects other than the featured
// one, so a project newer than Featured (such as this site) still appears.
func latestUpdates(byUpdate []models.Project) (featured *models.Project, ledger []models.Project) {
	for i := range byUpdate {
		project := &byUpdate[i]
		if featured == nil && project.Slug != siteSlug && project.Thumbnail().Path != "" {
			featured = project
		} else if len(ledger) < homeUpdateCount {
			ledger = append(ledger, *project)
		}
	}
	return featured, ledger
}

func (p *Portfolio) ProjectsIndex(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	sort, projects := sortUpdated, p.byUpdate
	if query.Get("sort") == sortNewest {
		sort = sortNewest
		projects = p.projects
	}

	tech := strings.TrimSpace(query.Get("tech"))
	if tech != "" {
		tech = canonicalTech(p.projects, tech)
		projects = slices.DeleteFunc(slices.Clone(projects), func(project models.Project) bool {
			return !usesTech(project, tech)
		})
	}

	p.templates.ProjectsIndex.Execute(w, r, ProjectsIndexData{
		Meta:        projectsMeta(),
		Projects:    projects,
		now:         p.now(),
		Total:       len(p.projects),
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

func (p *Portfolio) ProjectDetail(w http.ResponseWriter, r *http.Request) {
	i := p.projectIndex(r.PathValue("slug"))
	if i < 0 {
		p.NotFound(w, r)
		return
	}

	project := p.projects[i]
	data := ProjectDetailData{Meta: projectMeta(project), Project: project}
	if n := len(p.projects); n > 1 {
		data.Prev = &p.projects[(i+n-1)%n]
		data.Next = &p.projects[(i+1)%n]
	}
	p.templates.ProjectDetail.Execute(w, r, data)
}

func (p *Portfolio) projectIndex(slug string) int {
	return slices.IndexFunc(p.projects, func(project models.Project) bool { return project.Slug == slug })
}

// NotFound renders the branded 404 page. It is the catch-all for unmatched
// routes and for unknown project slugs; the page is noindex.
func (p *Portfolio) NotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Robots-Tag", "noindex")
	p.templates.NotFound.ExecuteStatus(w, r, http.StatusNotFound, NotFoundData{
		Meta: views.Meta{
			Title:       "Page not found | " + siteName,
			Description: "That page does not exist.",
			NoIndex:     true,
		},
	})
}
