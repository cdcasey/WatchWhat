package config

import (
	"errors"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"WATCHWHAT_TMDB_TOKEN": "tok"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Addr != ":8080" || c.DBPath != "/data/watchwhat.db" || c.PosterDir != "/data/posters" || c.TMDBLanguage != "en-US" || c.TMDBRegion != "US" || c.Location.String() != "UTC" {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestOverrides(t *testing.T) {
	c, err := Load(env(map[string]string{
		"WATCHWHAT_TMDB_TOKEN": "tok", "WATCHWHAT_ADDR": ":9000", "WATCHWHAT_DB_PATH": "/tmp/x.db", "WATCHWHAT_POSTER_DIR": "/cache/p",
		"WATCHWHAT_TMDB_LANGUAGE": "de-DE", "WATCHWHAT_TMDB_REGION": "de", "TZ": "America/Chicago",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Addr != ":9000" || c.DBPath != "/tmp/x.db" || c.PosterDir != "/cache/p" || c.TMDBLanguage != "de-DE" || c.TMDBRegion != "DE" || c.Location.String() != "America/Chicago" {
		t.Fatalf("overrides not applied: %+v", c)
	}
}

func TestMissingToken(t *testing.T) {
	if _, err := Load(env(nil)); !errors.Is(err, ErrMissingToken) {
		t.Fatalf("want ErrMissingToken, got %v", err)
	}
}

func TestBadTZ(t *testing.T) {
	if _, err := Load(env(map[string]string{"WATCHWHAT_TMDB_TOKEN": "t", "TZ": "Nowhere/Land"})); err == nil {
		t.Fatal("want error for invalid TZ")
	}
}

func TestBadRegion(t *testing.T) {
	for _, r := range []string{"USA", "U", "1A", "en-US"} {
		if _, err := Load(env(map[string]string{"WATCHWHAT_TMDB_TOKEN": "t", "WATCHWHAT_TMDB_REGION": r})); err == nil {
			t.Errorf("%q: want error", r)
		}
	}
}

func TestPosterDirFollowsDBPath(t *testing.T) {
	c, err := Load(env(map[string]string{"WATCHWHAT_TMDB_TOKEN": "t", "WATCHWHAT_DB_PATH": "data/watchwhat.db"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.PosterDir != "data/posters" {
		t.Fatalf("PosterDir = %q", c.PosterDir)
	}
}
