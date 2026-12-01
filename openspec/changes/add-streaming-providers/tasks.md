# Tasks

## 1. TMDB client

- [x] 1.1 Append `watch/providers` to `/movie/{id}` and the base `/tv/{id}` request; parse the configured region into `[]Provider` (nil when the key is absent); verify against a fixture in TMDB's response shape, including region filtering, the empty region and the absent key
- [x] 1.2 Extend `tmdbtest` fake to serve appended `watch/providers` for movies and shows; verify the show request count is unchanged

## 2. Config

- [x] 2.1 Add `WATCHWHAT_TMDB_REGION` (default `US`, validated) and wire it into the TMDB client; add it to `.env.example` and README; verify config tests

## 3. Storage

- [x] 3.1 Migration `00002_media_providers.sql` and sqlc queries; verify migrate up/down/up and cascade delete
- [x] 3.2 Replace providers in the add/refresh write transaction; verify tests for add, manual refresh replacement, scheduled refresh replacement, empty region, and absent data keeping the stored set

## 4. UI

- [x] 4.1 Card logos (flatrate only) and detail "Where to watch" (all kinds); verify handler tests for both and for the empty case
- [x] 4.2 JustWatch attribution in the footer and the detail section
