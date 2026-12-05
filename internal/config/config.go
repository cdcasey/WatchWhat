// Package config parses WatchWhat's environment configuration.
package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	_ "time/tzdata" // distroless has no zoneinfo; TZ must resolve from the binary.
)

type Config struct {
	Addr         string
	DBPath       string
	TMDBToken    string
	TMDBLanguage string
	// TMDBRegion is the ISO 3166-1 alpha-2 country whose watch providers are shown.
	TMDBRegion string
	// PosterDir holds cached TMDB images. Defaults to "posters" next to DBPath.
	PosterDir string
	// Location defines "today" for schedules, air dates, and stale calculation.
	Location *time.Location
}

var ErrMissingToken = errors.New("WATCHWHAT_TMDB_TOKEN is required")

// Load reads configuration via getenv (os.Getenv in production).
func Load(getenv func(string) string) (Config, error) {
	c := Config{
		Addr:         or(getenv("WATCHWHAT_ADDR"), ":8080"),
		DBPath:       or(getenv("WATCHWHAT_DB_PATH"), "/data/watchwhat.db"),
		TMDBToken:    getenv("WATCHWHAT_TMDB_TOKEN"),
		TMDBLanguage: or(getenv("WATCHWHAT_TMDB_LANGUAGE"), "en-US"),
		TMDBRegion:   strings.ToUpper(strings.TrimSpace(or(getenv("WATCHWHAT_TMDB_REGION"), "US"))),
	}
	c.PosterDir = or(getenv("WATCHWHAT_POSTER_DIR"), filepath.Join(filepath.Dir(c.DBPath), "posters"))
	if c.TMDBToken == "" {
		return Config{}, ErrMissingToken
	}
	if !validRegion(c.TMDBRegion) {
		return Config{}, fmt.Errorf("invalid WATCHWHAT_TMDB_REGION %q: want a two-letter country code such as US", c.TMDBRegion)
	}
	loc, err := time.LoadLocation(or(getenv("TZ"), "UTC"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid TZ: %w", err)
	}
	c.Location = loc
	return c, nil
}

func validRegion(r string) bool {
	return len(r) == 2 && r[0] >= 'A' && r[0] <= 'Z' && r[1] >= 'A' && r[1] <= 'Z'
}

func or(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
