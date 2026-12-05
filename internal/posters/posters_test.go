package posters_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/chriscasey/watchwhat/internal/posters"
	"github.com/chriscasey/watchwhat/internal/tmdb/tmdbtest"
)

func setup(t *testing.T) (*posters.Cache, *tmdbtest.Images, http.Handler) {
	t.Helper()
	im := tmdbtest.NewImages(t)
	c := posters.New(t.TempDir(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	c.BaseURL = im.URL
	mux := http.NewServeMux()
	mux.Handle("GET /posters/{size}/{file}", c)
	return c, im, mux
}

func get(h http.Handler, path string, hdr ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestURL(t *testing.T) {
	if got := posters.URL("/a.jpg", "w185"); got != "/posters/w185/a.jpg" {
		t.Fatal(got)
	}
	if posters.URL("", "w185") != "" {
		t.Fatal("empty path should give empty URL")
	}
	if got := posters.LogoURL("/n.png"); got != "/posters/w92/n.png" {
		t.Fatal(got)
	}
}

func TestMissThenHit(t *testing.T) {
	c, im, h := setup(t)
	rec := get(h, "/posters/w185/abc.jpg")
	if rec.Code != 200 || rec.Body.String() != tmdbtest.Body("w185", "abc.jpg") {
		t.Fatalf("miss: %d %q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/jpeg" {
		t.Fatalf("content type %q", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Fatalf("cache-control %q", cc)
	}
	if rec.Header().Get("ETag") != `"w185-abc"` || rec.Header().Get("Last-Modified") == "" {
		t.Fatalf("validators: %v", rec.Header())
	}
	if _, err := os.Stat(filepath.Join(c.Dir, "w185", "abc.jpg")); err != nil {
		t.Fatal("not written to disk:", err)
	}

	// Hit: served from disk even with the upstream down.
	im.Set(func(im *tmdbtest.Images) { im.Down = true })
	rec = get(h, "/posters/w185/abc.jpg")
	if rec.Code != 200 || rec.Body.String() != tmdbtest.Body("w185", "abc.jpg") {
		t.Fatalf("hit: %d %q", rec.Code, rec.Body.String())
	}
	if im.Calls() != 1 {
		t.Fatalf("upstream calls = %d, want 1", im.Calls())
	}

	// Conditional requests.
	if rec := get(h, "/posters/w185/abc.jpg", "If-None-Match", `"w185-abc"`); rec.Code != http.StatusNotModified {
		t.Fatalf("If-None-Match: %d", rec.Code)
	}
}

func TestSurvivesNewCache(t *testing.T) {
	c, im, h := setup(t)
	get(h, "/posters/w342/abc.jpg")
	c2 := posters.New(c.Dir, c.Log)
	c2.BaseURL = "http://127.0.0.1:1" // unreachable: must not be needed
	if _, err := c2.Get(t.Context(), "w342", "abc.jpg"); err != nil {
		t.Fatal(err)
	}
	if im.Calls() != 1 {
		t.Fatal(im.Calls())
	}
}

func TestInvalidSizeOrPath(t *testing.T) {
	_, im, h := setup(t)
	for _, p := range []string{
		"/posters/original/abc.jpg",
		"/posters/w500/abc.jpg",
		"/posters/w185/abc.svg",
		"/posters/w185/abc",
		"/posters/w185/.tmp-123",
		"/posters/w185/..%2Fsecret.jpg",
		"/posters/w185/a%2Fb.jpg",
		"/posters/w185/a.b.jpg",
	} {
		if rec := get(h, p); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d", p, rec.Code)
		}
	}
	if im.Calls() != 0 {
		t.Fatalf("upstream called %d times: %v", im.Calls(), im.Requests)
	}
}

func TestUpstreamFailureNotCached(t *testing.T) {
	c, im, h := setup(t)
	im.Set(func(im *tmdbtest.Images) { im.Down = true })
	rec := get(h, "/posters/w185/abc.jpg")
	if rec.Code != http.StatusBadGateway || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	entries, _ := os.ReadDir(filepath.Join(c.Dir, "w185"))
	if len(entries) != 0 {
		t.Fatalf("left files behind: %v", entries)
	}
	// Recovers once upstream is back.
	im.Set(func(im *tmdbtest.Images) { im.Down = false })
	if rec := get(h, "/posters/w185/abc.jpg"); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
}

func TestUpstreamNotFound(t *testing.T) {
	_, im, h := setup(t)
	im.Set(func(im *tmdbtest.Images) { im.Missing["w185/gone.jpg"] = true })
	if rec := get(h, "/posters/w185/gone.jpg"); rec.Code != http.StatusNotFound || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
}

func TestUpstreamNonImage(t *testing.T) {
	c, _, h := setup(t)
	html := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<script>"))
	}))
	defer html.Close()
	c.BaseURL = html.URL
	if rec := get(h, "/posters/w185/abc.jpg"); rec.Code != http.StatusBadGateway {
		t.Fatal(rec.Code)
	}
}

func TestConcurrentMissesFetchOnce(t *testing.T) {
	c, im, _ := setup(t)
	gate := make(chan struct{})
	im.Set(func(im *tmdbtest.Images) { im.Gate = gate })
	const n = 8
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := c.Get(context.Background(), "w342", "abc.jpg")
			errs <- err
		}()
	}
	// Let every goroutine reach the singleflight before releasing the fetch.
	for im.Calls() == 0 {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)
	close(gate)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if im.Calls() != 1 {
		t.Fatalf("upstream calls = %d, want 1", im.Calls())
	}
}

func TestCancelledCallerDoesNotFailOthers(t *testing.T) {
	c, im, _ := setup(t)
	gate := make(chan struct{})
	im.Set(func(im *tmdbtest.Images) { im.Gate = gate })
	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan error, 1)
	go func() { _, err := c.Get(ctx, "w185", "abc.jpg"); first <- err }()
	for im.Calls() == 0 {
		time.Sleep(time.Millisecond)
	}
	second := make(chan error, 1)
	go func() { _, err := c.Get(context.Background(), "w185", "abc.jpg"); second <- err }()
	cancel()
	if err := <-first; err == nil {
		t.Fatal("cancelled caller should get an error")
	}
	close(gate)
	if err := <-second; err != nil {
		t.Fatal(err)
	}
}

func TestWarm(t *testing.T) {
	c, im, _ := setup(t)
	c.Warm("/p.jpg", []string{"/n.jpg", ""})
	c.Wait()
	for _, f := range []string{"w185/p.jpg", "w342/p.jpg", "w92/n.jpg"} {
		if _, err := os.Stat(filepath.Join(c.Dir, f)); err != nil {
			t.Errorf("%s not warmed", f)
		}
	}
	c.Warm("/p.jpg", nil) // already cached: no upstream calls
	c.Wait()
	if im.Calls() != 3 {
		t.Fatalf("calls = %d", im.Calls())
	}
}
