package status

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/DryWaters/bitofbytes/models"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type trackedBody struct {
	reader   io.Reader
	read     int
	closed   bool
	closeErr error
}

func (b *trackedBody) Read(p []byte) (int, error) {
	n, err := b.reader.Read(p)
	b.read += n
	return n, err
}
func (b *trackedBody) Close() error { b.closed = true; return b.closeErr }

type failedReader struct{}

func (failedReader) Read([]byte) (int, error) { return 0, errors.New("internal diagnostic") }

func TestTargetsCoverEveryProject(t *testing.T) {
	projects := models.Projects()
	targets := projectTargets(projects)
	if len(targets) != len(projects) {
		t.Fatalf("targets=%d projects=%d", len(targets), len(projects))
	}
	seen := map[string]bool{}
	for i, target := range targets {
		if target.name != projects[i].Name || seen[target.name] {
			t.Errorf("missing or duplicate project: %q", target.name)
		}
		seen[target.name] = true
		u, err := url.Parse(target.url)
		if err != nil {
			t.Fatal(err)
		}
		host := projects[i].Slug + ".bitofbytes.io"
		if projects[i].Slug == "bitofbytes" {
			host = "bitofbytes.io"
		}
		path := "/health"
		if projects[i].Slug == "noted" || projects[i].Slug == "anthology" {
			path = "/api/health"
		}
		if u.Scheme != "https" || u.Host != host || u.Path != path || u.User != nil || u.RawQuery != "" {
			t.Errorf("unexpected endpoint for %s: %s", target.name, target.url)
		}
	}
}

func TestCheckResponseAndBodyBounds(t *testing.T) {
	for _, tt := range []struct {
		name     string
		code     int
		reader   io.Reader
		closeErr error
		want     bool
	}{
		{"healthy", 200, strings.NewReader("ok"), nil, true},
		{"empty success", 204, strings.NewReader(""), nil, true},
		{"failure", 503, strings.NewReader("internal diagnostic"), nil, false},
		{"unauthorized", 401, strings.NewReader("login"), nil, false},
		{"oversized", 200, strings.NewReader(strings.Repeat("x", maxBody*2)), nil, false},
		{"read error", 200, failedReader{}, nil, false},
		{"close error", 200, strings.NewReader("ok"), errors.New("close"), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := &trackedBody{reader: tt.reader, closeErr: tt.closeErr}
			c := newChecker(nil)
			c.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: tt.code, Body: body, Header: make(http.Header)}, nil
			})
			if got := c.check(context.Background(), "https://example.test/health"); got != tt.want {
				t.Errorf("up=%v want=%v", got, tt.want)
			}
			if !body.closed || body.read > maxBody+1 {
				t.Errorf("body closed=%v read=%d", body.closed, body.read)
			}
		})
	}
}

func TestCheckRejectsRedirectsAndTimeouts(t *testing.T) {
	var loginCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			http.Redirect(w, r, "/login", http.StatusFound)
		case "/login":
			loginCalls.Add(1)
		case "/slow":
			<-r.Context().Done()
		}
	}))
	defer server.Close()
	c := newChecker(nil)
	defer c.client.CloseIdleConnections()
	if c.check(context.Background(), server.URL+"/health") || loginCalls.Load() != 0 {
		t.Fatal("redirect was followed or considered up")
	}
	c.client.Timeout = 20 * time.Millisecond
	if c.check(context.Background(), server.URL+"/slow") {
		t.Fatal("timeout considered up")
	}
	c.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, errors.New("connection failure") })
	if c.check(context.Background(), "https://example.test/health") {
		t.Fatal("network failure considered up")
	}
}

type checkFixture struct {
	*Checker
	clock time.Time
}

func newCheckFixture() *checkFixture {
	f := &checkFixture{
		Checker: newChecker([]target{{"Example", "https://example.test/health"}}),
		clock:   time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC),
	}
	f.now = func() time.Time { return f.clock }
	return f
}

func (f *checkFixture) probe(code int, latency time.Duration) Entry {
	f.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		f.clock = f.clock.Add(latency)
		return &http.Response{StatusCode: code, Body: http.NoBody}, nil
	})
	f.poll(context.Background())
	return f.Snapshot()[0]
}

func TestSnapshotLifecycle(t *testing.T) {
	f := newCheckFixture()
	if e := f.Snapshot()[0]; e.Up || e.Latency != 0 || e.HasLastDown || e.HasUptime {
		t.Fatalf("unknown: %+v", e)
	}
	if e := f.probe(200, 142*time.Millisecond); !e.Up || e.Latency != 142*time.Millisecond || e.HasLastDown {
		t.Fatalf("healthy: %+v", e)
	}
	f.Snapshot()[0].Name = "changed"
	if f.Snapshot()[0].Name != "Example" {
		t.Fatal("snapshot aliases state")
	}

	if e := f.probe(503, 30*time.Millisecond); e.Up || e.Latency != 0 || !e.HasLastDown || e.LastDownAgo != 0 {
		t.Fatalf("failed: %+v", e)
	}
	failedAt := f.clock
	f.clock = f.clock.Add(5 * time.Minute)
	e := f.probe(200, 7*time.Millisecond)
	if !e.Up || e.Latency != 7*time.Millisecond || !e.HasLastDown || e.LastDownAgo != f.clock.Sub(failedAt) {
		t.Fatalf("recovered: %+v", e)
	}

	f.clock = f.clock.Add(staleAfter)
	e = f.Snapshot()[0]
	if e.Up || e.Latency != 0 || !e.HasLastDown || e.LastDownAgo != f.clock.Sub(failedAt) {
		t.Fatalf("stale: %+v", e)
	}
}

func TestCanceledCheckPreservesSnapshot(t *testing.T) {
	f := newCheckFixture()
	f.probe(503, 0)
	for range minUptimeSamples - 1 {
		f.clock = f.clock.Add(time.Minute)
		f.probe(200, 0)
	}
	before := f.Snapshot()[0]
	if !before.HasLastDown || before.LastDownAgo == 0 || !before.HasUptime || before.Uptime24h != 900 {
		t.Fatalf("prior failure and uptime: %+v", before)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		cancel()
		<-r.Context().Done()
		return nil, r.Context().Err()
	})
	f.poll(ctx)
	if after := f.Snapshot()[0]; after != before {
		t.Fatalf("shutdown changed snapshot: before=%+v after=%+v", before, after)
	}
}

func TestEntryText(t *testing.T) {
	for _, tt := range []struct {
		ago  time.Duration
		want string
	}{
		{0, "Last down just now"},
		{59 * time.Second, "Last down just now"},
		{time.Minute, "Last down 1 min ago"},
		{59*time.Minute + 59*time.Second, "Last down 59 min ago"},
		{time.Hour, "Last down 1 hr ago"},
		{23 * time.Hour, "Last down 23 hr ago"},
		{24 * time.Hour, "Last down 1 d ago"},
		{50 * time.Hour, "Last down 2 d ago"},
	} {
		if got := (Entry{HasLastDown: true, LastDownAgo: tt.ago}).LastDownText(); got != tt.want {
			t.Errorf("%v: %q want %q", tt.ago, got, tt.want)
		}
	}
	if got := (Entry{Up: true, Latency: 400 * time.Microsecond}).LatencyText(); got != "<1 ms" {
		t.Errorf("sub-millisecond latency: %q", got)
	}
}

func TestSnapshotDoesNotMarkConcurrentSuccessDown(t *testing.T) {
	c := newChecker([]target{{"Example", "https://example.test/health"}})
	now := time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)
	c.results[0] = result{up: true, checked: now.Add(-time.Second)}
	c.now = func() time.Time {
		// Model a check finishing just after the snapshot samples its clock.
		// It may publish only if the snapshot has not locked the results yet.
		// TryLock makes this interleaving deterministic without timed sleeps.
		if c.mu.TryLock() {
			c.results[0] = result{up: true, checked: now.Add(time.Nanosecond)}
			c.mu.Unlock()
		}
		return now
	}
	if !c.Snapshot()[0].Up {
		t.Fatal("a concurrent successful check was incorrectly reported down")
	}
}

func TestRunAlreadyCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	c := newChecker([]target{{"Example", "https://example.test/health"}})
	c.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Error("unexpected check after cancellation")
		return nil, context.Canceled
	})
	c.Run(ctx)
}

func TestRunImmediateBoundedNonBlockingAndCanceled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		targets := make([]target, concurrency+1)
		for i := range targets {
			targets[i] = target{"Example", "https://example.test/health"}
		}
		c := newChecker(targets)
		var active, calls atomic.Int32
		c.client.Timeout = 0
		c.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			calls.Add(1)
			active.Add(1)
			defer active.Add(-1)
			<-r.Context().Done()
			return nil, r.Context().Err()
		})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go c.Run(ctx)
		synctest.Wait()
		if active.Load() != concurrency {
			t.Fatalf("initial active checks = %d, want %d", active.Load(), concurrency)
		}
		// A blocked transport must leave snapshots available across ticks.
		time.Sleep(2 * pollInterval)
		for _, entry := range c.Snapshot() {
			if entry.Up || entry.HasLastDown {
				t.Fatalf("unfinished check has a result: %+v", entry)
			}
		}
		if calls.Load() != concurrency {
			t.Fatal("polls overlapped or concurrency exceeded")
		}
		cancel()
		synctest.Wait()
		if active.Load() != 0 {
			t.Fatal("checks still running")
		}
	})
}

func TestRepeatedPollingAndConcurrentSnapshots(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newChecker([]target{{"A", "https://a.test"}, {"B", "https://b.test"}})
		var calls atomic.Int32
		c.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
			calls.Add(1)
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go c.Run(ctx)
		synctest.Wait()
		for range 4 {
			go func() {
				time.Sleep(pollInterval)
				for range 100 {
					c.Snapshot()
				}
			}()
		}
		time.Sleep(pollInterval)
		synctest.Wait()
		if got := int(calls.Load()); got != 2*len(c.targets) {
			t.Fatalf("two polls made %d checks", got)
		}
	})
}
