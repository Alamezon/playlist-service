-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX IF NOT EXISTS playlists_title_trgm_idx
  ON playlists USING gin (title gin_trgm_ops);

CREATE INDEX IF NOT EXISTS playlists_description_trgm_idx
  ON playlists USING gin (description gin_trgm_ops);

CREATE INDEX IF NOT EXISTS playlists_owner_updated_idx
  ON playlists (owner_user_id, updated_at DESC);

CREATE INDEX IF NOT EXISTS playlists_public_updated_idx
  ON playlists (is_public, updated_at DESC);

-- +goose Down
DROP INDEX IF EXISTS playlists_public_updated_idx;
DROP INDEX IF EXISTS playlists_owner_updated_idx;
DROP INDEX IF EXISTS playlists_description_trgm_idx;
DROP INDEX IF EXISTS playlists_title_trgm_idx;
