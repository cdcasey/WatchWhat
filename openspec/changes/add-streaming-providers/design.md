# Design

## Context

The catalog already fetches `/movie/{id}` and `/tv/{id}` on add and refresh (see the archived bootstrap design, D8 and D9). Provider data should ride along with those fetches and be stored, so list and detail views keep rendering from cached data when TMDB is down.

## Decisions

### P1. Fetch with `append_to_response=watch/providers`

TMDB supports appending `watch/providers` to the movie and TV detail endpoints. The response carries a `watch/providers` key with the same shape as the standalone `/{movie|tv}/{id}/watch/providers` endpoint: `results` keyed by ISO 3166-1 country code, each with a `link` and optional `flatrate`, `free`, `ads`, `rent` and `buy` arrays of `{provider_id, provider_name, logo_path, display_priority}`. Confirmed from TMDB support threads (append works on both detail endpoints; it does not work on search). TMDB itself documents that the data comes from JustWatch and must be attributed.

- Movies: the single `/movie/{id}` request gains the append. Still one request.
- Shows: the base `/tv/{id}` request gains the append; season chunks are unchanged. Request count is unchanged.
- The standalone endpoint is not used. It would add a request per item for the same data.

The payload contains every region; the client keeps `Client.Region` only and filters client-side.

### P2. Missing vs empty

`tmdb.Movie.Providers` / `tmdb.Show.Providers` are `nil` when the response has no `watch/providers` key, and an empty slice when the key is present but the region has nothing. The catalog replaces stored providers only for a non-nil value. An unexpected response shape therefore keeps the last known set instead of wiping it, while a title that genuinely leaves every service in the region is cleared.

### P3. Schema

```sql
CREATE TABLE media_providers (
  media_id         INTEGER NOT NULL REFERENCES media(id) ON DELETE CASCADE,
  provider_id      INTEGER NOT NULL,
  name             TEXT    NOT NULL,
  logo_path        TEXT,
  kind             TEXT    NOT NULL CHECK (kind IN ('flatrate','free','ads','rent','buy')),
  display_priority INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (media_id, kind, provider_id)
);
```

Rows are per (item, kind, provider), since one service can both rent and sell a title. Names and logos are denormalized; there is no shared provider table because nothing else references providers. Region is not stored: there is one region per deployment.

Writes happen inside the existing add/refresh transaction: delete the item's rows, insert the new set.

### P4. Freshness

Providers refresh whenever the item does: on add, on manual refresh, and in the scheduled refresher. The scheduled refresher still only covers airing TV shows in backlog/watching (D9). Movies and ended shows update only on manual refresh. That matches the story's scope; widening the refresher (for example, a weekly provider-only pass) is a possible follow-up.

Changing `WATCHWHAT_TMDB_REGION` takes effect per item on its next refresh. Existing items show no providers until refreshed after this migration.

### P5. UI

- Cards: `flatrate` logos only, 24px, `title` and `alt` set to the provider name, below the year/type line. Nothing is rendered when there are none.
- Detail: a "Where to watch" section after the overview with groups Stream (`flatrate`), Free (`free` + `ads`), Rent, Buy. Groups with no providers are omitted; the whole section is omitted when the item has none.
- Logos load from TMDB's image CDN at `w92` (sharp at 2x), like posters. A provider with no logo shows its initial.
- Attribution: a site-wide footer ("Streaming availability from JustWatch via TMDB"), because cards with logos appear on most pages, plus a line in the detail section.

### P6. Config

`WATCHWHAT_TMDB_REGION`, default `US`, trimmed and upper-cased. Startup fails unless it is two letters A–Z.

## Risks / Trade-offs

- JustWatch data through TMDB is occasionally empty or stale for hours. The UI degrades to showing nothing.
- One extra query per item when building list items (`ListMediaProviders`). Lists are dozens of rows, and `build` already issues a per-item episode lookup.
