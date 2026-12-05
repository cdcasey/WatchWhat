# Proposal

## Why

Deciding what to watch tonight usually stops at "where is it?". Showing which services stream each show or movie on its card and detail page removes that lookup. TMDB exposes this as watch-provider data, sourced from JustWatch and keyed by country.

## What Changes

- The TMDB client requests `watch/providers` alongside the movie and TV details it already fetches, and keeps the providers for one configured region.
- New config `WATCHWHAT_TMDB_REGION` (default `US`).
- New `media_providers` table. Providers are written when media is added and replaced on every manual and scheduled refresh.
- Cards show subscription ("flatrate") provider logos. The detail page adds a "Where to watch" section listing stream, free, rent and buy.
- JustWatch is credited in the page footer and in the detail page section.

**Out of scope**: filtering lists by service, per-household or per-person regions, deep links to a provider's page for the title.

## Capabilities

### New Capabilities
<!-- None. -->

### Modified Capabilities
- `media-catalog`: stores and displays watch providers for the configured region, and keeps them current on refresh.
