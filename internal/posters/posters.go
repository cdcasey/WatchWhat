// Package posters serves TMDB poster and logo images from a local disk cache,
// fetching from TMDB's image CDN on a miss.
package posters

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// DefaultBaseURL is TMDB's image CDN; a size and a poster path are appended.
const DefaultBaseURL = "https://image.tmdb.org/t/p"

// Sizes the views use: w92 for search rows and provider logos, w185/w342 for cards.
var sizes = map[string]bool{"w92": true, "w185": true, "w342": true}

// TMDB image paths are a single token plus extension. SVG is deliberately
// excluded: third-party SVG served from our origin could run script.
var fileRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}\.(jpg|jpeg|png|webp)$`)

const (
	maxBytes     = 5 << 20
	fetchTimeout = 20 * time.Second
)

var (
	// ErrNotFound: invalid size/path, or TMDB has no such image.
	ErrNotFound = errors.New("poster not found")
	// ErrUpstream: TMDB could not be reached or returned something unusable.
	ErrUpstream = errors.New("poster upstream failed")
)

// URL is the app-local URL for a TMDB image path at size (w92, w185, w342).
// An empty path gives an empty URL.
func URL(path, size string) string {
	if path == "" {
		return ""
	}
	return "/posters/" + size + "/" + strings.TrimPrefix(path, "/")
}

// LogoURL is the app-local URL for a provider logo (w92, sharp at 2x for ~40px).
func LogoURL(path string) string { return URL(path, "w92") }

// Valid reports whether size and file (no leading slash) may be served.
func Valid(size, file string) bool { return sizes[size] && fileRe.MatchString(file) }

type Cache struct {
	Dir     string
	BaseURL string
	HTTP    *http.Client
	Log     *slog.Logger

	group singleflight.Group
	warm  sync.WaitGroup
}

func New(dir string, log *slog.Logger) *Cache {
	return &Cache{Dir: dir, BaseURL: DefaultBaseURL, HTTP: &http.Client{Timeout: fetchTimeout}, Log: log}
}

func (c *Cache) path(size, file string) string { return filepath.Join(c.Dir, size, file) }

// Get returns the local file path for size/file, fetching it on a miss.
// Concurrent misses for the same image share one download.
func (c *Cache) Get(ctx context.Context, size, file string) (string, error) {
	if !Valid(size, file) {
		return "", ErrNotFound
	}
	p := c.path(size, file)
	if exists(p) {
		return p, nil
	}
	// Detach from the request: a waiter may still need the result after the
	// caller that started the download has gone away.
	ch := c.group.DoChan(size+"/"+file, func() (any, error) {
		if exists(p) {
			return nil, nil
		}
		fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), fetchTimeout)
		defer cancel()
		return nil, c.fetch(fctx, size, file, p)
	})
	select {
	case res := <-ch:
		return p, res.Err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func exists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.Mode().IsRegular()
}

func (c *Cache) fetch(ctx context.Context, size, file, dst string) error {
	u := strings.TrimRight(c.BaseURL, "/") + "/" + size + "/" + file
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return fmt.Errorf("%w: %s/%s", ErrNotFound, size, file)
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("%w: HTTP %d", ErrUpstream, resp.StatusCode)
	}
	if mt, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type")); !strings.HasPrefix(mt, "image/") {
		return fmt.Errorf("%w: content type %q", ErrUpstream, resp.Header.Get("Content-Type"))
	}

	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// The .tmp- prefix can never match fileRe, so partial files are never served.
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	n, err := io.Copy(tmp, io.LimitReader(resp.Body, maxBytes+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	switch {
	case err != nil:
		return fmt.Errorf("%w: reading body: %v", ErrUpstream, err)
	case n > maxBytes:
		return fmt.Errorf("%w: image over %d bytes", ErrUpstream, maxBytes)
	case n == 0:
		return fmt.Errorf("%w: empty body", ErrUpstream)
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

// ServeHTTP serves GET /posters/{size}/{file}.
func (c *Cache) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	size, file := r.PathValue("size"), r.PathValue("file")
	p, err := c.Get(r.Context(), size, file)
	if err != nil {
		if r.Context().Err() != nil {
			return // client went away
		}
		w.Header().Set("Cache-Control", "no-store")
		if errors.Is(err, ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		c.Log.Warn("poster fetch failed", "size", size, "file", file, "err", err)
		http.Error(w, "poster unavailable", http.StatusBadGateway)
		return
	}
	f, err := os.Open(p)
	if err != nil {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "poster unavailable", http.StatusInternalServerError)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "poster unavailable", http.StatusInternalServerError)
		return
	}
	// TMDB image paths are content-addressed: a new image gets a new path.
	h := w.Header()
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	h.Set("ETag", `"`+size+"-"+strings.TrimSuffix(file, filepath.Ext(file))+`"`)
	h.Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, file, fi.ModTime(), f)
}

// Warm fetches an item's card poster sizes and its provider logos in the
// background. Failures are logged at debug level; on-demand fetches cover them.
func (c *Cache) Warm(posterPath string, logoPaths []string) {
	type job struct{ size, file string }
	var jobs []job
	if posterPath != "" {
		f := strings.TrimPrefix(posterPath, "/")
		jobs = append(jobs, job{"w185", f}, job{"w342", f})
	}
	for _, l := range logoPaths {
		if l != "" {
			jobs = append(jobs, job{"w92", strings.TrimPrefix(l, "/")})
		}
	}
	if len(jobs) == 0 {
		return
	}
	c.warm.Add(1)
	go func() {
		defer c.warm.Done()
		for _, j := range jobs {
			if _, err := c.Get(context.Background(), j.size, j.file); err != nil {
				c.Log.Debug("poster warm-up failed", "size", j.size, "file", j.file, "err", err)
			}
		}
	}()
}

// Wait blocks until pending warm-ups finish (tests, shutdown).
func (c *Cache) Wait() { c.warm.Wait() }
