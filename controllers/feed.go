package controllers

import (
	"encoding/xml"
	"net/http"
	"time"

	"github.com/DryWaters/bitofbytes/models"
	"github.com/DryWaters/bitofbytes/views"
)

const atomNamespace = "http://www.w3.org/2005/Atom"

type atomFeed struct {
	XMLName  xml.Name    `xml:"feed"`
	XMLNS    string      `xml:"xmlns,attr"`
	ID       string      `xml:"id"`
	Title    string      `xml:"title"`
	Subtitle string      `xml:"subtitle"`
	Updated  string      `xml:"updated"`
	Links    []atomLink  `xml:"link"`
	Author   atomAuthor  `xml:"author"`
	Entries  []atomEntry `xml:"entry"`
}

type atomLink struct {
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
	Href string `xml:"href,attr"`
}

type atomAuthor struct {
	Name string `xml:"name"`
	URI  string `xml:"uri"`
}

type atomEntry struct {
	ID      string   `xml:"id"`
	Title   string   `xml:"title"`
	Updated string   `xml:"updated"`
	Link    atomLink `xml:"link"`
	Summary string   `xml:"summary"`
}

// Feed serves feed.xml: every project update as an Atom entry, newest first.
// The updates only change with a deploy, so readers may cache it for an hour.
func (p *Portfolio) Feed(w http.ResponseWriter, r *http.Request) {
	writeFeed(w, "/feed.xml", atomFeed{
		ID:       views.SiteURL + "/updates",
		Title:    "BitOfBytes project updates",
		Subtitle: "Every update to Daniel Waters's side projects, newest first.",
	}, p.updates)
}

// ProjectFeed serves /projects/{slug}/feed.xml: the Atom feed of one project's
// updates. An unknown slug is the branded 404 page.
func (p *Portfolio) ProjectFeed(w http.ResponseWriter, r *http.Request) {
	i := p.projectIndex(r.PathValue("slug"))
	if i < 0 {
		p.NotFound(w, r)
		return
	}
	project := p.projects[i]
	writeFeed(w, projectFeedPath(project.Slug), atomFeed{
		ID:       views.SiteURL + projectPath(project.Slug),
		Title:    project.Name + " updates | " + siteName,
		Subtitle: "Every update to " + project.Name + ", newest first.",
	}, p.byProject[project.Slug])
}

func projectFeedPath(slug string) string {
	return projectPath(slug) + "/feed.xml"
}

// writeFeed writes a newest-first list of updates as Atom.
func writeFeed(w http.ResponseWriter, path string, feed atomFeed, updates []models.FeedEntry) {
	feed.XMLNS = atomNamespace
	feed.Author = atomAuthor{Name: "Daniel Waters", URI: views.SiteURL + "/"}
	feed.Links = []atomLink{
		{Rel: "self", Type: "application/atom+xml", Href: views.SiteURL + path},
		{Rel: "alternate", Type: "text/html", Href: feed.ID},
	}
	var newest time.Time
	if len(updates) > 0 {
		newest = updates[0].Date
	}
	feed.Updated = newest.Format(time.RFC3339)
	for _, update := range updates {
		feed.Entries = append(feed.Entries, atomEntry{
			ID:      update.ID(),
			Title:   update.Name + " update",
			Updated: update.Date.Format(time.RFC3339),
			Link:    atomLink{Rel: "alternate", Type: "text/html", Href: views.SiteURL + projectPath(update.Slug)},
			Summary: update.Note,
		})
	}

	body, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		http.Error(w, "There was an error building the feed.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/atom+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(body)
}

// UpdatesIndex serves /updates. ?project=<slug> narrows it to one project's
// updates; an unknown slug is ignored, so a stale link still shows the list.
func (p *Portfolio) UpdatesIndex(w http.ResponseWriter, r *http.Request) {
	data := UpdatesIndexData{
		Meta:     updatesMeta(),
		Updates:  p.updates,
		Total:    len(p.updates),
		FeedHref: "/feed.xml",
		Filters:  p.filters,
	}
	slug := r.URL.Query().Get("project")
	for i, filter := range p.filters {
		if filter.Slug == slug {
			data.Project = &p.filters[i]
			data.Updates = p.byProject[slug]
			data.FeedHref = projectFeedPath(slug)
			break
		}
	}
	p.templates.UpdatesIndex.Execute(w, r, data)
}
