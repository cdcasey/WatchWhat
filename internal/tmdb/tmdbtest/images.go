package tmdbtest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Images fakes TMDB's image CDN (https://image.tmdb.org/t/p/{size}/{file}).
// Any well-formed request gets a small JPEG-typed body naming the image,
// unless Missing or Down says otherwise.
type Images struct {
	*httptest.Server
	mu sync.Mutex
	// Missing paths ("w185/x.jpg") return 404.
	Missing map[string]bool
	// Down makes every request return 503.
	Down bool
	// Gate, if set, is received from before each response (to hold requests open).
	Gate     chan struct{}
	Requests []string
}

func NewImages(t testing.TB) *Images {
	im := &Images{Missing: map[string]bool{}}
	im.Server = httptest.NewServer(http.HandlerFunc(im.serve))
	t.Cleanup(im.Close)
	return im
}

// Body is what the fake serves for size/file.
func Body(size, file string) string { return "img:" + size + "/" + file }

func (im *Images) Set(fn func(im *Images)) {
	im.mu.Lock()
	defer im.mu.Unlock()
	fn(im)
}

func (im *Images) Calls() int {
	im.mu.Lock()
	defer im.mu.Unlock()
	return len(im.Requests)
}

func (im *Images) serve(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/")
	im.mu.Lock()
	im.Requests = append(im.Requests, p)
	down, missing, gate := im.Down, im.Missing[p], im.Gate
	im.mu.Unlock()
	if gate != nil {
		<-gate
	}
	switch {
	case down:
		http.Error(w, "down", http.StatusServiceUnavailable)
	case missing:
		http.NotFound(w, r)
	default:
		size, file, _ := strings.Cut(p, "/")
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write([]byte(Body(size, file)))
	}
}
