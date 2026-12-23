package models

import (
	"slices"
	"strings"
	"time"
)

// RecentWindow is how recently a project must have been updated to count as
// recently updated: it earns the "Updated recently" badge, and every update
// inside it counts toward the home changelog total. It is a rolling window,
// not a calendar month.
const RecentWindow = 30 * 24 * time.Hour

// LatestUpdate returns the first update, or the zero value for an empty history.
func (p Project) LatestUpdate() ProjectUpdate {
	if len(p.Updates) == 0 {
		return ProjectUpdate{}
	}
	return p.Updates[0]
}

// UpdatedOn is the date of the latest update.
func (p Project) UpdatedOn() time.Time {
	return p.LatestUpdate().Date
}

// UpdatedWithin reports whether the last update falls within d before now.
func (p Project) UpdatedWithin(now time.Time, d time.Duration) bool {
	return within(p.UpdatedOn(), now, d)
}

// within reports whether t is a known date within d before now.
func within(t, now time.Time, d time.Duration) bool {
	return !t.IsZero() && !t.After(now) && now.Sub(t) <= d
}

// DateShort is the update date as "Sep 6".
func (u ProjectUpdate) DateShort() string {
	return u.Date.Format("Jan 2")
}

// DateLong is the update date as "Sep 6, 2026".
func (u ProjectUpdate) DateLong() string {
	return u.Date.Format("Jan 2, 2006")
}

// StartedLong is the first commit as "Jul 13, 2026".
func (p Project) StartedLong() string {
	return p.FirstCommitDate.Format("Jan 2, 2006")
}

// StartedMonth is the first commit as "Jul 2026".
func (p Project) StartedMonth() string {
	return p.FirstCommitDate.Format("Jan 2006")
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

// TimelineUpdates returns up to three updates for the detail page.
func (p Project) TimelineUpdates() []ProjectUpdate {
	return p.Updates[:min(len(p.Updates), 3)]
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
	newest := func(a, b Project) int { return b.FirstCommitDate.Compare(a.FirstCommitDate) }
	if slices.IsSortedFunc(projects, newest) {
		return projects
	}
	sorted := slices.Clone(projects)
	slices.SortStableFunc(sorted, newest)
	return sorted
}
