package status

import (
	"testing"
	"time"
)

func TestRingOverwritesOldestWhenFull(t *testing.T) {
	now := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	var r ring
	// The first two samples fail. Two extra successes must replace both.
	for i := range historyCapacity + 2 {
		r.add(now, i >= 2)
	}
	if up, total := r.count(now, uptimeWindow); up != historyCapacity || total != historyCapacity {
		t.Fatalf("up=%d total=%d want %d successes", up, total, historyCapacity)
	}
}

func TestRingCountWindow(t *testing.T) {
	now := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	var r ring
	r.add(now.Add(-25*time.Hour), false)            // outside the window
	r.add(now.Add(-uptimeWindow), false)            // exactly on the cutoff: outside
	r.add(now.Add(-uptimeWindow+time.Second), true) // just inside
	r.add(now.Add(-time.Hour), false)
	r.add(now, true)                  // taken now: inside
	r.add(now.Add(time.Second), true) // clock went backwards: ignored
	if up, total := r.count(now, uptimeWindow); up != 2 || total != 3 {
		t.Fatalf("up=%d total=%d want 2 of 3", up, total)
	}
}

func TestUptimePermille(t *testing.T) {
	for _, tt := range []struct {
		name      string
		up, total int
		want      int
		ok        bool
	}{
		{"no data", 0, 0, 0, false},
		{"too few samples", 9, 9, 0, false},
		{"minimum all up", 10, 10, 1000, true},
		{"minimum all down", 0, 10, 0, true},
		{"rounds down", 1439, 1440, 999, true},
		{"one failure never reads 100", 9999, 10000, 999, true},
		{"two thirds", 20, 30, 666, true},
		{"half", 720, 1440, 500, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := uptimePermille(tt.up, tt.total)
			if got != tt.want || ok != tt.ok {
				t.Errorf("got %d,%v want %d,%v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestSnapshotUptimeCollectsThenReports(t *testing.T) {
	f := newCheckFixture()
	for range minUptimeSamples - 1 {
		f.probe(200, 0)
		f.clock = f.clock.Add(time.Minute)
	}
	if e := f.Snapshot()[0]; e.HasUptime {
		t.Fatalf("still collecting after %d samples: %+v", minUptimeSamples-1, e)
	}

	if e := f.probe(503, 0); !e.HasUptime || e.Uptime24h != 900 {
		t.Fatalf("9 of 10: %+v", e)
	}

	f.clock = f.clock.Add(uptimeWindow - time.Minute)
	if e := f.Snapshot()[0]; e.HasUptime {
		t.Fatalf("aged-out samples still counted: %+v", e)
	}
}

func TestHistoryKeepsEverySampleInWindowWithJitter(t *testing.T) {
	now := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	var r ring
	// An early failure, then a full day of polls whose completions drift a few
	// seconds earlier than one per minute, so 1441 samples fall in the window.
	start := now.Add(-uptimeWindow + 4*time.Second)
	r.add(start, false)
	const polls = 1440
	for i := 1; i <= polls; i++ {
		r.add(start.Add(time.Duration(i)*(uptimeWindow-4*time.Second)/polls), true)
	}
	up, total := r.count(now, uptimeWindow)
	if total != polls+1 || up != polls {
		t.Fatalf("up=%d total=%d want %d of %d: the early failure was dropped", up, total, polls, polls+1)
	}
	if permille, ok := uptimePermille(up, total); !ok || permille != 999 {
		t.Fatalf("permille=%d ok=%v want 999", permille, ok)
	}
}
