-- +goose Up
-- Watch providers (TMDB watch/providers, sourced from JustWatch) for the
-- configured region. Replaced wholesale on every add and refresh.
CREATE TABLE media_providers (
  media_id         INTEGER NOT NULL REFERENCES media(id) ON DELETE CASCADE,
  provider_id      INTEGER NOT NULL,
  name             TEXT    NOT NULL,
  logo_path        TEXT,
  kind             TEXT    NOT NULL CHECK (kind IN ('flatrate','free','ads','rent','buy')),
  display_priority INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (media_id, kind, provider_id)
);

-- +goose Down
DROP TABLE media_providers;
