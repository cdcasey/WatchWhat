## RENAMED Requirements
- FROM: `### Requirement: Hotlinked artwork`
- TO: `### Requirement: Cached artwork`

## MODIFIED Requirements

### Requirement: Cached artwork
Poster images and provider logos SHALL be served by the app from a local disk cache keyed by TMDB size and path, with an appropriately sized image for each context (small for search rows and logos, medium for cards). On a cache miss the app SHALL fetch the image from TMDB's image CDN, store it, and serve it. Only the sizes the views use SHALL be served; any other size or a malformed path SHALL return 404. Cached images SHALL survive restarts and SHALL be served with long-lived cache headers. Adding or refreshing an item SHALL fetch its card poster and provider logos into the cache in the background. Items without a poster, and images that cannot be fetched, SHALL show a placeholder with the title.

#### Scenario: Missing poster
- **WHEN** an item has no poster on TMDB
- **THEN** its card shows a placeholder containing the title

#### Scenario: Served from cache when TMDB is down
- **WHEN** an item's poster was cached and TMDB's image CDN is unreachable
- **THEN** its card still shows the poster

#### Scenario: Uncached poster while TMDB is down
- **WHEN** a poster is not cached and TMDB's image CDN is unreachable
- **THEN** the poster request returns an error status, nothing is cached, and the card shows the title placeholder

#### Scenario: Disallowed size or path
- **WHEN** a poster is requested with a size other than w92, w185 or w342, or a path that is not a single TMDB file name
- **THEN** the app returns 404 without contacting TMDB
