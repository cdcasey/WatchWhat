# Proposal

## Why

Posters and provider logos are hotlinked from `image.tmdb.org`. Every page load depends on TMDB's CDN and on the viewer's device reaching the internet; when the CDN is slow or down, pages show title placeholders instead of art. Hotlinking also tells a third party what the household is browsing. The bootstrap design deferred thumbnail caching and already stores `poster_path` for it.

## What Changes

- New route `GET /posters/{size}/{file}` serves TMDB images from a disk cache and fetches from TMDB on a miss. Sizes are limited to `w92`, `w185` and `w342`.
- The cache lives next to the database by default (`/data/posters` in the container), so it survives restarts. New config `WATCHWHAT_POSTER_DIR` overrides it.
- Templates point poster `src`/`srcset` and provider logos at the local route.
- Adding or refreshing an item warms its card posters and provider logos in the background.
- No eviction. Expected disk use is tens of MB.

**Out of scope**: eviction or size caps, image resizing in the app, caching for other image types (backdrops, stills).

## Capabilities

### New Capabilities
<!-- None. -->

### Modified Capabilities
- `media-catalog`: poster images are served by the app from a local cache instead of loaded directly from TMDB's CDN.
