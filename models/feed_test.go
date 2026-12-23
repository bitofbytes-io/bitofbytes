package models

import (
	"slices"
	"testing"
)

func TestUpdatesOfFlattensNewestFirst(t *testing.T) {
	t.Parallel()

	projects := []Project{
		{
			Slug: "carma",
			Name: "Carma",
			Updates: []ProjectUpdate{
				{Date: Date(2026, 10, 15), Note: "Added VIN decoding."},
				{Date: Date(2026, 10, 4), Note: "Secured cookies."},
			},
		},
		{
			Slug: "noted",
			Name: "Noted",
			Updates: []ProjectUpdate{
				{Date: Date(2026, 10, 15), Note: "Added search."},
				{Date: Date(2026, 10, 9), Note: "Fixed the reader."},
			},
		},
	}

	got := UpdatesOf(projects)
	want := []FeedEntry{
		{Slug: "carma", Name: "Carma", ProjectUpdate: projects[0].Updates[0]},
		{Slug: "noted", Name: "Noted", ProjectUpdate: projects[1].Updates[0]},
		{Slug: "noted", Name: "Noted", ProjectUpdate: projects[1].Updates[1]},
		{Slug: "carma", Name: "Carma", ProjectUpdate: projects[0].Updates[1]},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("UpdatesOf() =\n%v\nwant\n%v", got, want)
	}
	if id := got[0].ID(); id != "tag:bitofbytes.io,2026-10-15:carma" {
		t.Errorf("ID() = %q", id)
	}
	if date := got[3].DateLong(); date != "Oct 4, 2026" {
		t.Errorf("DateLong() = %q", date)
	}
}

func TestCatalogueUpdatesHaveUniqueIDs(t *testing.T) {
	t.Parallel()

	projects := Projects()
	want := 0
	for _, project := range projects {
		want += len(project.Updates)
	}
	entries := UpdatesOf(projects)
	if len(entries) != want {
		t.Fatalf("UpdatesOf(Projects()) has %d entries, want %d", len(entries), want)
	}

	ids := map[string]bool{}
	for i, entry := range entries {
		if ids[entry.ID()] {
			t.Errorf("duplicate ID %q", entry.ID())
		}
		ids[entry.ID()] = true
		if entry.Note == "" {
			t.Errorf("%s has an empty note", entry.ID())
		}
		if i > 0 && entry.Date.After(entries[i-1].Date) {
			t.Errorf("entry %d (%s) is newer than the one before it", i, entry.ID())
		}
	}
}
