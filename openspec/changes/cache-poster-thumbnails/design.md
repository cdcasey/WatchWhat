# Design

## Context

Posters and provider logos are `<img>` tags pointing at `https://image.tmdb.org/t/p/{size}{path}` (bootstrap design, "Images"; streaming providers P5). The poster box shows the title behind the image, so a failed load already degrades to a placeholder without JS. The container has one persistent volume, `/data`, which holds the SQLite database.

## Decisions

### C1. Route and validation

`GET /posters/{size}/{file}`, where `file` is the TMDB path without its leading slash (`/posters/w185/abc.jpg` for `poster_path = "/abc.jpg"`).

- `size` must be `w92`, `w185` or `w342`. Those are the only sizes the views use (w92 for search rows and provider logos, w185/w342 in the card `srcset`).
- `file` must match `^[A-Za-z0-9_-]{1,128}\.(jpg|jpeg|png|webp)$`. TMDB image paths are a single random token plus extension, so this admits all of them and rules out `/`, `..` and anything else that could leave the cache directory. SVG is excluded on purpose: serving third-party SVG from our own origin would allow script.
- Anything else is a plain 404 with no upstream request.

Provider logos use the same route at `w92`. They come from the same CDN and have the same availability and privacy problem, so there is no reason to treat them differently.

### C2. Storage

Files live at `{dir}/{size}/{file}`. `dir` is `WATCHWHAT_POSTER_DIR`, defaulting to a `posters` directory next to the database (`/data/posters` in the container, `data/posters` for `make dev`). Deriving it from `WATCHWHAT_DB_PATH` keeps it on the volume without new config in the common case.

A miss downloads to a temp file in the same directory (`.tmp-*`, which the file-name pattern can never request), then renames it into place. Readers therefore see either nothing or a complete file. Concurrent misses for the same `{size}/{file}` share one download via `singleflight`. The download uses a context detached from the request (with its own 20s timeout), so one browser cancelling does not fail the other waiters.

Upstream responses are accepted only with status 200, an `image/*` content type, and a body of at most 5 MB. A TMDB 404 maps to our 404; any other failure maps to 502. Failures are not cached, so the next request retries.

### C3. Response headers

TMDB image paths are content-addressed (a changed poster gets a new path), so a cached file never changes:

- `Cache-Control: public, max-age=31536000, immutable`
- `ETag: "{size}-{token}"` (derived from the path, no hashing needed)
- `Last-Modified` from the file's mtime, via `http.ServeContent`, which also answers `If-None-Match`/`If-Modified-Since` and range requests.
- `X-Content-Type-Options: nosniff`. Content type comes from the extension.

Error responses send `Cache-Control: no-store` so a browser retries later. `/posters/` is exempt from the `Vary: HX-Request` header and from debug request logging, like `/static/`.

### C4. URL helper

`posters.URL(path, size)` and `posters.LogoURL(path)` replace `tmdb.PosterURL` and `tmdb.LogoURL`. The templates are otherwise unchanged: same sizes, same `srcset`, same placeholder.

### C5. Warm-up

`catalog.Service` gains an optional `Warm func(posterPath string, logoPaths []string)` hook, called after add and refresh commit (including the scheduled refresher). The server wires it to the cache, which fetches w185 and w342 for the poster and w92 for each logo in a background goroutine, skipping files already present. Errors are logged at debug level and otherwise ignored; the on-demand path covers anything warm-up misses. Search-row thumbnails (w92) are not warmed: most search results are never added.

Items added before this change are not warmed until they are next refreshed. They fill on first view instead.

### C6. Eviction: none

The catalog is a household's list, so hundreds of items, not thousands. Rough per-item cost: w185 ≈ 15 KB, w342 ≈ 35 KB, plus a few w92 logos ≈ 5 KB each, shared across items. Searches add w92 thumbnails for results that are viewed but never added, about 5 KB each.

Estimate: 500 catalog items ≈ 25–30 MB, plus a few MB of search thumbnails per year. That does not justify an eviction policy. Deleting the directory is always safe; it refills on demand.

## Risks / Trade-offs

- A first view of an uncached poster now goes browser → app → TMDB instead of browser → TMDB. It is slower once, then faster from the app on the tailnet.
- The cache directory is inside the volume, so a tar of the volume includes it. The documented backups use SQLite's `.backup`, which does not.
- A crash mid-download can leave a `.tmp-*` file in a size directory. It is never served and is a few KB at most.
- Orphaned files remain after an item is removed or its poster changes. Under C6 that is acceptable.
