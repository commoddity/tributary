-- name: GetInstanceBranding :one
SELECT id, full_logo, full_content_type, icon_logo, icon_content_type,
       favicon_logo, favicon_content_type, updated_at
FROM instance_branding
WHERE id = 1;

-- name: UpsertInstanceBranding :exec
INSERT INTO instance_branding (
  id, full_logo, full_content_type, icon_logo, icon_content_type,
  favicon_logo, favicon_content_type, updated_at
) VALUES (
  1, sqlc.arg(full_logo), sqlc.arg(full_content_type),
  sqlc.arg(icon_logo), sqlc.arg(icon_content_type),
  sqlc.narg(favicon_logo), sqlc.narg(favicon_content_type), now()
)
ON CONFLICT (id) DO UPDATE SET
  full_logo = EXCLUDED.full_logo,
  full_content_type = EXCLUDED.full_content_type,
  icon_logo = EXCLUDED.icon_logo,
  icon_content_type = EXCLUDED.icon_content_type,
  favicon_logo = EXCLUDED.favicon_logo,
  favicon_content_type = EXCLUDED.favicon_content_type,
  updated_at = now();

-- name: DeleteInstanceBranding :exec
DELETE FROM instance_branding
WHERE id = 1;
