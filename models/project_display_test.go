package models

import (
	"slices"
	"testing"
	"time"
)

func TestProjectDisplayDates(t *testing.T) {
	t.Parallel()

	p := Project{Updates: []ProjectUpdate{{Date: Date(2026, 9, 6)}}, FirstCommitDate: Date(2025, 10, 30)}
	for _, tt := range []struct{ name, got, want string }{
		{"DateShort", p.LatestUpdate().DateShort(), "Sep 6"},
		{"DateLong", p.LatestUpdate().DateLong(), "Sep 6, 2026"},
		{"StartedLong", p.StartedLong(), "Oct 30, 2025"},
		{"StartedMonth", p.StartedMonth(), "Oct 2025"},
	} {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

func TestProjectWithoutUpdates(t *testing.T) {
	t.Parallel()
	p := Project{}
	if !p.UpdatedOn().IsZero() || p.LatestUpdate().Note != "" || len(p.TimelineUpdates()) != 0 {
		t.Error("empty project has an update")
	}
}

func TestProjectUpdatedWithin(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.September, 24, 12, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		lastUpdate time.Time
		want       bool
	}{
		{Date(2026, 9, 6), true},
		{Date(2026, 8, 26), true},
		{Date(2026, 8, 25), false},
		{Date(2026, 9, 30), false},
	} {
		if got := (Project{Updates: []ProjectUpdate{{Date: tt.lastUpdate}}}).UpdatedWithin(now, RecentWindow); got != tt.want {
			t.Errorf("UpdatedWithin(%q) = %v, want %v", tt.lastUpdate, got, tt.want)
		}
	}
}

func TestProjectTimelineUpdatesKeepsThreeMostRecent(t *testing.T) {
	t.Parallel()

	p := Project{Updates: []ProjectUpdate{
		{Date: Date(2026, 9, 25), Note: "Improved search."},
		{Date: Date(2026, 9, 6), Note: "Made rating saves reliable."},
		{Date: Date(2026, 8, 28), Note: "Refreshed the trophy room."},
		{Date: Date(2026, 8, 2), Note: "Added a license."},
	}}
	want := slices.Clone(p.Updates[:3])
	if got := p.TimelineUpdates(); !slices.Equal(got, want) {
		t.Errorf("TimelineUpdates = %+v, want %+v", got, want)
	}
	if len(UpdatesOf([]Project{p})) != 4 {
		t.Error("the feed should include updates beyond the timeline limit")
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
		{Slug: "older", Updates: []ProjectUpdate{{Date: Date(2026, 8, 3)}}},
		{Slug: "first", Updates: []ProjectUpdate{{Date: Date(2026, 9, 6)}}},
		{Slug: "second", Updates: []ProjectUpdate{{Date: Date(2026, 9, 6)}}},
		{Slug: "newest", Updates: []ProjectUpdate{{Date: Date(2026, 9, 14)}}},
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
		{Slug: "older", FirstCommitDate: Date(2026, 1, 1)},
		{Slug: "first", FirstCommitDate: Date(2026, 2, 1)},
		{Slug: "second", FirstCommitDate: Date(2026, 2, 1)},
	}
	sorted := ByFirstCommit(input)
	if sorted[0].Slug != "first" || sorted[1].Slug != "second" || sorted[2].Slug != "older" {
		t.Errorf("unexpected order: %v", sorted)
	}
	if input[0].Slug != "older" {
		t.Error("sorting changed the input")
	}
}
