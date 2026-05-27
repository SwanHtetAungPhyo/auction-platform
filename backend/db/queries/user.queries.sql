-- name: UpsertGoogleUser :one
INSERT INTO users (email, display_name, google_id, avatar_url, email_verified)
VALUES ($1, $2, $3, $4, true)
ON CONFLICT (email) DO UPDATE
    SET display_name   = EXCLUDED.display_name,
        google_id      = EXCLUDED.google_id,
        avatar_url     = EXCLUDED.avatar_url,
        email_verified = true,
        updated_at     = now()
RETURNING id, email, display_name, active;

-- name: GetUserByID :one
SELECT id, email, display_name, active
FROM users
WHERE id = $1;

-- name: GetUserRoles :many
SELECT role FROM user_roles WHERE user_id = $1;

-- name: GrantDefaultRole :exec
INSERT INTO user_roles (user_id, role)
VALUES ($1, 'buyer')
ON CONFLICT DO NOTHING;

-- name: SaveRefreshToken :exec
INSERT INTO refresh_tokens (user_id, token_hash, expires_at, user_agent, ip_address)
VALUES ($1, $2, $3, $4, $5);

-- name: GetAndRevokeRefreshToken :one
UPDATE refresh_tokens
SET revoked_at = now()
WHERE token_hash = $1
  AND revoked_at IS NULL
  AND expires_at > now()
RETURNING user_id, id;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = now()
WHERE token_hash = $1;

-- name: TouchSession :exec
UPDATE refresh_tokens
SET last_seen = now()
WHERE id = $1
  AND revoked_at IS NULL;

-- name: ListActiveSessions :many
SELECT id, user_id, user_agent, ip_address, created_at, last_seen, expires_at
FROM refresh_tokens
WHERE user_id = $1
  AND revoked_at IS NULL
  AND expires_at > now()
ORDER BY last_seen DESC;

-- name: GetSession :one
SELECT id, user_id, user_agent, ip_address, created_at, last_seen, expires_at
FROM refresh_tokens
WHERE id = $1
  AND user_id = $2
  AND revoked_at IS NULL
  AND expires_at > now();

-- name: RevokeSessionByID :one
UPDATE refresh_tokens
SET revoked_at = now()
WHERE id = $1
  AND user_id = $2
  AND revoked_at IS NULL
RETURNING id;

-- name: RevokeOtherSessions :execrows
UPDATE refresh_tokens
SET revoked_at = now()
WHERE user_id = $1
  AND id != $2
  AND revoked_at IS NULL;

-- name: RevokeAllSessionsByUser :execrows
UPDATE refresh_tokens
SET revoked_at = now()
WHERE user_id = $1
  AND revoked_at IS NULL;
