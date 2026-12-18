package models

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// RecentWindow is how recently a project must have been updated to count as
// recently updated: it earns the "Updated recently" badge, and every update
// inside it counts toward the home changelog total. It is a rolling window,
// not a calendar month.
const RecentWindow = 30 * 24 * time.Hour

const lastUpdateLayout = "January 2, 2006"

// UpdatedOn is LastUpdate as a date, or the zero time when it cannot be parsed.
func (p Project) UpdatedOn() time.Time {
	t, _ := time.Parse(lastUpdateLayout, p.LastUpdate)
	return t
}

// StartedOn is FirstCommitDate as a date, or the zero time when it cannot be parsed.
func (p Project) StartedOn() time.Time {
	t, _ := time.Parse(time.DateOnly, p.FirstCommitDate)
	return t
}

// UpdatedWithin reports whether the last update falls within d before now.
func (p Project) UpdatedWithin(now time.Time, d time.Duration) bool {
	return within(p.UpdatedOn(), now, d)
}

// within reports whether t is a known date within d before now.
func within(t, now time.Time, d time.Duration) bool {
	return !t.IsZero() && !t.After(now) && now.Sub(t) <= d
}

// UpdatedShort is the last update as "Sep 6".
func (p Project) UpdatedShort() string {
	return formatOr(p.UpdatedOn(), "Jan 2", p.LastUpdate)
}

// UpdatedLong is the last update as "Sep 6, 2026".
func (p Project) UpdatedLong() string {
	return formatOr(p.UpdatedOn(), "Jan 2, 2006", p.LastUpdate)
}

// StartedLong is the first commit as "Jul 13, 2026".
func (p Project) StartedLong() string {
	return formatOr(p.StartedOn(), "Jan 2, 2006", p.FirstCommitDate)
}

// StartedMonth is the first commit as "Jul 2026".
func (p Project) StartedMonth() string {
	return formatOr(p.StartedOn(), "Jan 2006", p.FirstCommitDate)
}

// HeroImage lets detail pages feature a different view from the list thumbnail.
func (p Project) HeroImage() ProjectScreenshot {
	for _, screenshot := range p.Screenshots {
		if screenshot.Hero && screenshot.Path != "" {
			return screenshot
		}
	}
	return p.Thumbnail()
}

// TimelineUpdates returns the latest update followed by at most two older ones.
func (p Project) TimelineUpdates() []ProjectUpdate {
	updates := make([]ProjectUpdate, 0, 1+min(len(p.PreviousUpdates), 2))
	updates = append(updates, ProjectUpdate{Date: p.UpdatedLong(), Note: p.Notes})
	for _, update := range p.PreviousUpdates[:min(len(p.PreviousUpdates), 2)] {
		date, err := time.Parse(lastUpdateLayout, update.Date)
		if err == nil {
			update.Date = date.Format("Jan 2, 2006")
		}
		updates = append(updates, update)
	}
	return updates
}

// Thumbnail is the first screenshot that has an image, or a zero value.
func (p Project) Thumbnail() ProjectScreenshot {
	for _, screenshot := range p.Screenshots {
		if screenshot.Path != "" {
			return screenshot
		}
	}
	return ProjectScreenshot{}
}

// TechPreview is the first few technologies, for compact listings.
func (p Project) TechPreview() []string {
	return p.Tech[:min(len(p.Tech), 4)]
}

// StackSummary is the first three technologies joined with middle dots.
func (p Project) StackSummary() string {
	return strings.Join(p.Tech[:min(len(p.Tech), 3)], " · ")
}

// SortByLastUpdate returns a copy of projects, most recently updated first.
// Projects updated on the same day keep their relative order.
func SortByLastUpdate(projects []Project) []Project {
	sorted := slices.Clone(projects)
	slices.SortStableFunc(sorted, func(a, b Project) int {
		return b.UpdatedOn().Compare(a.UpdatedOn())
	})
	return sorted
}

// ByFirstCommit returns a read-only view, newest first, preserving ties.
// The production catalogue already has this order.
func ByFirstCommit(projects []Project) []Project {
	newest := func(a, b Project) int { return cmp.Compare(b.FirstCommitDate, a.FirstCommitDate) }
	if slices.IsSortedFunc(projects, newest) {
		return projects
	}
	sorted := slices.Clone(projects)
	slices.SortStableFunc(sorted, newest)
	return sorted
}

func formatOr(t time.Time, layout, fallback string) string {
	if t.IsZero() {
		return fallback
	}
	return t.Format(layout)
}
