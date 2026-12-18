package models

import (
	"slices"
	"testing"
	"time"
)

func TestProjectDisplayDates(t *testing.T) {
	t.Parallel()

	p := Project{LastUpdate: "September 6, 2026", FirstCommitDate: "2025-10-30"}
	for _, tt := range []struct{ name, got, want string }{
		{"UpdatedShort", p.UpdatedShort(), "Sep 6"},
		{"UpdatedLong", p.UpdatedLong(), "Sep 6, 2026"},
		{"StartedLong", p.StartedLong(), "Oct 30, 2025"},
		{"StartedMonth", p.StartedMonth(), "Oct 2025"},
	} {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
		}
	}

	bad := Project{LastUpdate: "soon", FirstCommitDate: "someday"}
	if got := bad.UpdatedLong(); got != "soon" {
		t.Errorf("unparseable UpdatedLong = %q, want the raw value", got)
	}
}

func TestProjectUpdatedWithin(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.September, 24, 12, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		lastUpdate string
		want       bool
	}{
		{"September 6, 2026", true},
		{"August 26, 2026", true},
		{"August 25, 2026", false},
		{"September 30, 2026", false},
		{"not a date", false},
	} {
		if got := (Project{LastUpdate: tt.lastUpdate}).UpdatedWithin(now, RecentWindow); got != tt.want {
			t.Errorf("UpdatedWithin(%q) = %v, want %v", tt.lastUpdate, got, tt.want)
		}
	}
}

func TestProjectTimelineUpdatesKeepsThreeMostRecent(t *testing.T) {
	t.Parallel()

	p := Project{
		LastUpdate: "September 25, 2026",
		Notes:      "Improved search.",
		PreviousUpdates: []ProjectUpdate{
			{Date: "September 6, 2026", Note: "Made rating saves reliable."},
			{Date: "August 28, 2026", Note: "Refreshed the trophy room."},
			{Date: "August 2, 2026", Note: "Added a license."},
		},
	}
	want := []ProjectUpdate{
		{Date: "Sep 25, 2026", Note: "Improved search."},
		{Date: "Sep 6, 2026", Note: "Made rating saves reliable."},
		{Date: "Aug 28, 2026", Note: "Refreshed the trophy room."},
	}
	if got := p.TimelineUpdates(); !slices.Equal(got, want) {
		t.Errorf("TimelineUpdates = %+v, want %+v", got, want)
	}
	if p.PreviousUpdates[0].Date != "September 6, 2026" {
		t.Error("TimelineUpdates modified source data")
	}
}

func TestProjectListingHelpers(t *testing.T) {
	t.Parallel()

	p := Project{
		Tech: []string{"Go", "HTMX", "PostgreSQL", "Docker", "Goose"},
		Screenshots: []ProjectScreenshot{
			{Title: "Pending"},
			{Title: "Home", Path: "/static/projects/x/home.png"},
		},
	}
	if got := p.TechPreview(); !slices.Equal(got, []string{"Go", "HTMX", "PostgreSQL", "Docker"}) {
		t.Errorf("TechPreview = %v", got)
	}
	if got, want := p.StackSummary(), "Go · HTMX · PostgreSQL"; got != want {
		t.Errorf("StackSummary = %q, want %q", got, want)
	}
	if got := p.Thumbnail().Title; got != "Home" {
		t.Errorf("Thumbnail = %q, want the first screenshot with an image", got)
	}
	if got := (Project{}).Thumbnail().Path; got != "" {
		t.Errorf("Thumbnail without screenshots = %q, want empty", got)
	}
}

func TestSortByLastUpdateKeepsSameDayOrder(t *testing.T) {
	t.Parallel()

	projects := []Project{
		{Slug: "older", LastUpdate: "August 3, 2026"},
		{Slug: "first", LastUpdate: "September 6, 2026"},
		{Slug: "second", LastUpdate: "September 6, 2026"},
		{Slug: "newest", LastUpdate: "September 14, 2026"},
	}
	var got []string
	for _, p := range SortByLastUpdate(projects) {
		got = append(got, p.Slug)
	}
	if want := []string{"newest", "first", "second", "older"}; !slices.Equal(got, want) {
		t.Fatalf("SortByLastUpdate = %v, want %v", got, want)
	}
	if projects[0].Slug != "older" {
		t.Fatal("SortByLastUpdate modified its input")
	}
}

func TestProjectHeroImage(t *testing.T) {
	t.Parallel()
	thumbnail := ProjectScreenshot{Path: "library.webp"}
	reader := ProjectScreenshot{Path: "reader.webp", Hero: true}
	p := Project{Screenshots: []ProjectScreenshot{thumbnail, {Hero: true}, reader}}
	if p.HeroImage() != reader || p.Thumbnail() != thumbnail {
		t.Error("detail hero should use the designated image without changing the thumbnail")
	}
	p.Screenshots = p.Screenshots[:2]
	if p.HeroImage() != thumbnail {
		t.Error("missing hero should fall back to the first available image")
	}
	if (Project{}).HeroImage().Path != "" {
		t.Error("project without screenshots should have no hero image")
	}
}

func TestByFirstCommitNewestFirstKeepsSameDayOrder(t *testing.T) {
	t.Parallel()
	input := []Project{
		{Slug: "older", FirstCommitDate: "2026-01-01"},
		{Slug: "first", FirstCommitDate: "2026-02-01"},
		{Slug: "second", FirstCommitDate: "2026-02-01"},
	}
	sorted := ByFirstCommit(input)
	if sorted[0].Slug != "first" || sorted[1].Slug != "second" || sorted[2].Slug != "older" {
		t.Errorf("unexpected order: %v", sorted)
	}
	if input[0].Slug != "older" {
		t.Error("sorting changed the input")
	}
}
