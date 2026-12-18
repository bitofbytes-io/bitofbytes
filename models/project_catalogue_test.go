package models

import (
	"io/fs"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestProjectCatalogue(t *testing.T) {
	t.Parallel()

	projects := Projects()
	if len(projects) == 0 {
		t.Fatal("Projects() returned no projects")
	}

	static := os.DirFS("../static")
	seen := make(map[string]int, len(projects))
	for i, p := range projects {
		if strings.TrimSpace(p.Slug) == "" {
			t.Errorf("Projects()[%d] has an empty slug", i)
		}
		if prev, ok := seen[p.Slug]; ok {
			t.Errorf("Projects()[%d] repeats slug %q from index %d", i, p.Slug, prev)
		}
		seen[p.Slug] = i

		if i > 0 && p.FirstCommitDate > projects[i-1].FirstCommitDate {
			prev := projects[i-1]
			t.Errorf("%s (%s) should come before %s (%s)", p.Slug, p.FirstCommitDate, prev.Slug, prev.FirstCommitDate)
		}
		switch p.Hobby {
		case "", "piano", "videogames":
		default:
			t.Errorf("%s: unknown hobby %q", p.Slug, p.Hobby)
		}
		checkHistory(t, p)
		checkProjectURLs(t, p)
		checkScreenshots(t, static, p)
		checkProjectCopy(t, p)
	}
}

func checkHistory(t *testing.T, p Project) {
	t.Helper()
	started := p.StartedOn()
	if started.IsZero() || started.Format(time.DateOnly) != p.FirstCommitDate {
		t.Errorf("%s: invalid FirstCommitDate %q, want %q", p.Slug, p.FirstCommitDate, time.DateOnly)
	}
	newer := p.UpdatedOn()
	if newer.IsZero() || newer.Format(lastUpdateLayout) != p.LastUpdate {
		t.Errorf("%s: invalid LastUpdate %q, want %q", p.Slug, p.LastUpdate, lastUpdateLayout)
	}
	if len(p.PreviousUpdates) > 2 {
		t.Errorf("%s has %d previous updates, want at most 2", p.Slug, len(p.PreviousUpdates))
	}
	for j, update := range p.PreviousUpdates {
		date, err := time.Parse(lastUpdateLayout, update.Date)
		if err != nil || date.Format(lastUpdateLayout) != update.Date {
			t.Errorf("%s: invalid PreviousUpdates[%d].Date %q, want %q", p.Slug, j, update.Date, lastUpdateLayout)
			continue
		}
		if date.After(newer) {
			t.Errorf("%s history date %q is newer than %s", p.Slug, update.Date, newer.Format(lastUpdateLayout))
		}
		newer = date
	}
}

func checkProjectURLs(t *testing.T, p Project) {
	t.Helper()
	for field, raw := range map[string]string{
		"RepoURL":   p.RepoURL,
		"LiveURL":   p.LiveURL,
		"HealthURL": p.HealthURL,
	} {
		u, err := url.Parse(raw)
		if err != nil || !strings.HasPrefix(raw, "https://") || u.Hostname() == "" {
			t.Errorf("%s: %s %q is not an absolute HTTPS URL", p.Slug, field, raw)
		}
	}
}

func checkScreenshots(t *testing.T, static fs.FS, p Project) {
	t.Helper()
	for _, shot := range p.Screenshots {
		name, ok := strings.CutPrefix(shot.Path, "/static/")
		if !ok || !fs.ValidPath(name) || !strings.HasPrefix(name, "projects/"+p.Slug+"/") || strings.Contains(name, `\`) {
			t.Errorf("%s: invalid screenshot path %q under /static/", p.Slug, shot.Path)
			continue
		}
		info, err := fs.Stat(static, name)
		if err != nil {
			t.Errorf("%s: screenshot %q: %v", p.Slug, shot.Path, err)
		} else if !info.Mode().IsRegular() {
			t.Errorf("%s: screenshot %q is not a regular file", p.Slug, shot.Path)
		}
	}
}

func checkProjectCopy(t *testing.T, p Project) {
	t.Helper()
	fields := slices.Concat([]string{p.Name, p.Summary, p.Tagline, p.Notes}, p.Highlights, p.Paragraphs, p.Tech)
	for _, update := range p.PreviousUpdates {
		fields = append(fields, update.Note)
	}
	for _, shot := range p.Screenshots {
		fields = append(fields, shot.Title, shot.Alt, shot.Note)
	}
	for _, text := range fields {
		if strings.ContainsRune(text, '—') {
			t.Errorf("%s: copy contains an em dash: %q", p.Slug, text)
		}
	}
}
