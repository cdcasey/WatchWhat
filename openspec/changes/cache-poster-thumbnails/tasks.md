# Tasks

## 1. Cache

- [x] 1.1 `internal/posters`: validated `{size}/{file}`, disk lookup, singleflight miss fetch with atomic write, upstream status/type/size checks; verify hit, miss, concurrent misses, invalid size/path, upstream 404 and 5xx, no caching on failure
- [x] 1.2 HTTP handler with immutable `Cache-Control`, `ETag`, `Last-Modified`, `no-store` on errors; verify headers and 304 on `If-None-Match`

## 2. Config and wiring

- [x] 2.1 `WATCHWHAT_POSTER_DIR` (default `posters` next to the database); verify config tests; add to README
- [x] 2.2 Route `GET /posters/{size}/{file}`; exempt from `Vary` and request logging

## 3. Views

- [x] 3.1 Point poster `src`/`srcset` and provider logos at `/posters/...`; remove `tmdb.PosterURL`/`LogoURL`; verify handler tests for search rows, cards and logos

## 4. Warm-up

- [x] 4.1 `catalog.Service.Warm` hook after add and refresh; cache warms w185/w342 and logos in the background; verify add and refresh warm the cache via a fake image server
