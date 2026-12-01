-- name: DeleteMediaProviders :exec
DELETE FROM media_providers WHERE media_id = ?;

-- name: InsertMediaProvider :exec
INSERT INTO media_providers (media_id, provider_id, name, logo_path, kind, display_priority)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (media_id, kind, provider_id) DO NOTHING;

-- name: ListMediaProviders :many
SELECT provider_id, name, logo_path, kind
FROM media_providers
WHERE media_id = ?
ORDER BY display_priority, name, kind;
