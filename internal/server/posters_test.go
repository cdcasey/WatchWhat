package server_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/chriscasey/watchwhat/internal/tmdb"
	"github.com/chriscasey/watchwhat/internal/tmdb/tmdbtest"
)

func TestCardPostersUseLocalRoute(t *testing.T) {
	h := newHarness(t)
	h.fake.Movies[7] = &tmdbtest.Movie{ID: 7, Title: "Heat", PosterPath: "/heat.jpg"}
	if _, err := h.app.Catalog.Add(context.Background(), "movie", 7, "watching"); err != nil {
		t.Fatal(err)
	}
	body := h.get("/watching").Body.String()
	mustContain(t, body, `src="/posters/w185/heat.jpg"`, `srcset="/posters/w185/heat.jpg 185w, /posters/w342/heat.jpg 342w"`)
	mustNotContain(t, body, "image.tmdb.org")
}

func TestAddAndRefreshWarmPosterCache(t *testing.T) {
	h := newHarness(t)
	h.fake.Movies[7] = &tmdbtest.Movie{ID: 7, Title: "Heat", PosterPath: "/heat.jpg", Providers: map[string][]tmdb.Provider{"US": {
		{ID: 8, Name: "Netflix", LogoPath: "/netflix.jpg", Kind: "flatrate"},
	}}}
	id, err := h.app.Catalog.Add(context.Background(), "movie", 7, "watching")
	if err != nil {
		t.Fatal(err)
	}
	h.app.Posters.Wait()
	dir := h.app.Cfg.PosterDir
	for _, f := range []string{"w185/heat.jpg", "w342/heat.jpg", "w92/netflix.jpg"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("%s not warmed after add", f)
		}
	}

	h.fake.Set(func(f *tmdbtest.Fake) { f.Movies[7].PosterPath = "/heat2.jpg" })
	if rec := h.hx(http.MethodPost, "/media/"+itoa(id)+"/refresh", nil); rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	h.app.Posters.Wait()
	if _, err := os.Stat(filepath.Join(dir, "w342/heat2.jpg")); err != nil {
		t.Error("new poster not warmed after refresh")
	}
}

func TestPosterRouteServesFromCacheWhenTMDBDown(t *testing.T) {
	h := newHarness(t)
	rec := h.get("/posters/w185/abc.jpg")
	if rec.Code != 200 || rec.Body.String() != tmdbtest.Body("w185", "abc.jpg") {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	if v := rec.Header().Get("Vary"); v != "" {
		t.Fatalf("posters should not vary: %q", v)
	}
	h.images.Set(func(im *tmdbtest.Images) { im.Down = true })
	if rec := h.get("/posters/w185/abc.jpg"); rec.Code != 200 {
		t.Fatalf("cached: %d", rec.Code)
	}
	// Uncached while down: an error status, so the <img> fails and the
	// title placeholder behind it shows.
	if rec := h.get("/posters/w185/other.jpg"); rec.Code != http.StatusBadGateway {
		t.Fatalf("uncached: %d", rec.Code)
	}
}

func TestPosterRouteRejectsBadSizeAndPath(t *testing.T) {
	h := newHarness(t)
	for _, p := range []string{"/posters/original/abc.jpg", "/posters/w185/abc.svg", "/posters/w185/..%2F..%2Fwatchwhat.db"} {
		if rec := h.get(p); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d", p, rec.Code)
		}
	}
	if h.images.Calls() != 0 {
		t.Fatalf("upstream called: %v", h.images.Requests)
	}
}
