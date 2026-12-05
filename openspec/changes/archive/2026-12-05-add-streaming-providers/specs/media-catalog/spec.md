## ADDED Requirements

### Requirement: Streaming providers per item
The catalog SHALL store, for each item, the watch providers TMDB reports for the configured region (`WATCHWHAT_TMDB_REGION`, default `US`), with each provider's name, logo, kind (subscription, free, free with ads, rent, buy) and display priority. Providers SHALL be stored when the item is added and replaced whenever the item is refreshed, manually or automatically. Cards SHALL show subscription providers only. The detail view SHALL list every kind. Items with no providers in the region SHALL show nothing in their place. JustWatch SHALL be credited as the data source wherever providers are shown.

#### Scenario: Subscription logos on cards
- **WHEN** a movie streams on Netflix with a subscription and can be rented on Apple TV in the configured region
- **THEN** its card shows the Netflix logo and not Apple TV, and its detail view lists Netflix under Stream and Apple TV under Rent

#### Scenario: Providers change upstream
- **WHEN** a show moves from Netflix to Max on TMDB and the show is refreshed
- **THEN** its stored providers are Max only

#### Scenario: Not streaming in the region
- **WHEN** an item has no providers in the configured region
- **THEN** its card and detail view show no provider area, badge or error

#### Scenario: Attribution
- **WHEN** any page shows provider logos
- **THEN** the page credits JustWatch as the source
