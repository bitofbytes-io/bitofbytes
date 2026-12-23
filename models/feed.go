package models

import (
	"slices"
	"time"
)

// FeedEntry is one dated project update in the site-wide changelog.
type FeedEntry struct {
	Slug string
	Name string
	ProjectUpdate
}

// ID is the entry's stable Atom ID, "tag:bitofbytes.io,2026-10-15:carma".
func (e FeedEntry) ID() string {
	return "tag:bitofbytes.io," + e.Date.Format(time.DateOnly) + ":" + e.Slug
}

// Within reports whether the update falls within d before now.
func (e FeedEntry) Within(now time.Time, d time.Duration) bool {
	return within(e.Date, now, d)
}

// UpdatesOf flattens the updates of projects, newest first. Updates on the
// same day keep the order of projects.
func UpdatesOf(projects []Project) []FeedEntry {
	var entries []FeedEntry
	for _, project := range projects {
		for _, update := range project.Updates {
			entries = append(entries, FeedEntry{Slug: project.Slug, Name: project.Name, ProjectUpdate: update})
		}
	}
	slices.SortStableFunc(entries, func(a, b FeedEntry) int {
		return b.Date.Compare(a.Date)
	})
	return entries
}
