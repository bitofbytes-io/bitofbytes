package server

import (
	"encoding/xml"
	"html"
	"strings"
	"testing"
	"time"

	"github.com/DryWaters/bitofbytes/models"
)

type atomDoc struct {
	XMLName xml.Name `xml:"http://www.w3.org/2005/Atom feed"`
	ID      string   `xml:"id"`
	Title   string   `xml:"title"`
	Updated string   `xml:"updated"`
	Author  struct {
		Name string `xml:"name"`
	} `xml:"author"`
	Links []struct {
		Rel  string `xml:"rel,attr"`
		Href string `xml:"href,attr"`
	} `xml:"link"`
	Entries []struct {
		ID      string `xml:"id"`
		Title   string `xml:"title"`
		Updated string `xml:"updated"`
		Link    struct {
			Href string `xml:"href,attr"`
		} `xml:"link"`
		Summary string `xml:"summary"`
	} `xml:"entry"`
}

// Filter the global catalogue independently of the controller’s per-project index.
func updatesForSlug(all []models.FeedEntry, slug string) []models.FeedEntry {
	var updates []models.FeedEntry
	for _, update := range all {
		if update.Slug == slug {
			updates = append(updates, update)
		}
	}
	return updates
}

func TestAtomFeeds(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()
	const site = "https://bitofbytes.io"
	type feedCase struct {
		path, alternate, title string
		updates                []models.FeedEntry
	}
	all := models.UpdatesOf(models.Projects())
	cases := []feedCase{{"/feed.xml", "/updates", "BitOfBytes project updates", all}}
	for _, project := range models.Projects() {
		path := "/projects/" + project.Slug
		updates := updatesForSlug(all, project.Slug)
		cases = append(cases, feedCase{path + "/feed.xml", path, project.Name + " updates | BitOfBytes", updates})
	}

	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			rr := get(t, handler, tc.path)
			if got := rr.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/atom+xml") {
				t.Errorf("Content-Type = %q, want application/atom+xml", got)
			}
			if got := rr.Header().Get("Cache-Control"); got != "public, max-age=3600" {
				t.Errorf("Cache-Control = %q, want public, max-age=3600", got)
			}
			var feed atomDoc
			if err := xml.Unmarshal(rr.Body.Bytes(), &feed); err != nil {
				t.Fatalf("feed is not valid Atom XML: %v", err)
			}
			if feed.ID != site+tc.alternate || feed.Title != tc.title || feed.Author.Name != "Daniel Waters" {
				t.Errorf("feed id/title/author = %q/%q/%q", feed.ID, feed.Title, feed.Author.Name)
			}
			links := map[string]string{}
			for _, link := range feed.Links {
				links[link.Rel] = link.Href
			}
			if links["self"] != site+tc.path || links["alternate"] != site+tc.alternate {
				t.Errorf("feed links = %v", links)
			}
			if len(feed.Entries) != len(tc.updates) || len(tc.updates) == 0 {
				t.Fatalf("feed has %d entries, want %d", len(feed.Entries), len(tc.updates))
			}
			if want := tc.updates[0].Date.Format(time.RFC3339); feed.Updated != want {
				t.Errorf("feed updated = %q, want %q", feed.Updated, want)
			}
			for i, entry := range feed.Entries {
				update := tc.updates[i]
				if want := "tag:bitofbytes.io," + update.Date.Format(time.DateOnly) + ":" + update.Slug; entry.ID != want {
					t.Errorf("entry %d id = %q, want %q", i, entry.ID, want)
				}
				if entry.Title != update.Name+" update" || entry.Summary != update.Note {
					t.Errorf("entry %d title/summary = %q/%q", i, entry.Title, entry.Summary)
				}
				if want := update.Date.Format(time.RFC3339); entry.Updated != want {
					t.Errorf("entry %d updated = %q, want %q", i, entry.Updated, want)
				}
				if want := site + "/projects/" + update.Slug; entry.Link.Href != want {
					t.Errorf("entry %d link = %q, want %q", i, entry.Link.Href, want)
				}
			}
		})
	}
}

func TestUpdatesPage(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()
	checkPage := func(path, feed string, updates []models.FeedEntry) string {
		t.Helper()
		body := html.UnescapeString(get(t, handler, path).Body.String())
		rows := timelineRows(t, body, len(updates))
		for i, update := range updates {
			for _, want := range []string{
				`href="/projects/` + update.Slug + `"`,
				`class="nc-timeline__date">` + update.DateLong(),
				`class="nc-timeline__name">` + update.Name + `</span>`,
				`class="nc-timeline__text">` + update.Note + `</span>`,
			} {
				if !strings.Contains(rows[i], want) {
					t.Errorf("%s row %d missing %q", path, i, want)
				}
			}
		}
		if !strings.Contains(body, `href="`+feed+`" type="application/atom+xml">Atom feed`) {
			t.Errorf("%s missing feed link to %s", path, feed)
		}
		if got := strings.Count(body, `aria-current="true"`); got != 1 {
			t.Errorf("%s active chips = %d, want 1", path, got)
		}
		return body
	}

	updates := models.UpdatesOf(models.Projects())
	all := checkPage("/updates", "/feed.xml", updates)
	if !strings.Contains(all, `<a class="nc-chip" href="/updates" aria-current="true">All projects`) {
		t.Error("unfiltered page does not mark All projects current")
	}
	for _, project := range models.Projects() {
		path := "/updates?project=" + project.Slug
		if !strings.Contains(all, `href="`+path+`"`) {
			t.Errorf("updates page has no chip for %s", project.Slug)
		}
		body := checkPage(path, "/projects/"+project.Slug+"/feed.xml", updatesForSlug(updates, project.Slug))
		if !strings.Contains(body, `<a class="nc-chip" href="`+path+`" aria-current="true">`+project.Name) {
			t.Errorf("%s does not mark %s current", path, project.Name)
		}
		if !strings.Contains(body, `<a class="nc-chip" href="/updates">All projects`) {
			t.Errorf("%s missing All projects chip", path)
		}
	}
}

func TestUpdatesPageIgnoresUnknownProject(t *testing.T) {
	t.Parallel()
	handler := newTestHandler()

	got := get(t, handler, "/updates?project=nope").Body.String()
	if want := get(t, handler, "/updates").Body.String(); got != want {
		t.Error("unknown ?project= changed the updates page")
	}
}
