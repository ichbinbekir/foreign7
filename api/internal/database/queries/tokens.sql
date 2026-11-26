-- name: CreateToken :one
INSERT INTO api_tokens (user_id, token_hash, label)
VALUES ($1, $2, $3)
RETURNING id, user_id, label, created_at, last_used_at;

-- name: AuthenticateToken :one
-- Resolves a token hash to its user and records the use.
WITH t AS (
  UPDATE api_tokens SET last_used_at = now()
  WHERE token_hash = $1
  RETURNING user_id
)
SELECT u.id, u.name, u.created_at
FROM users u
JOIN t ON t.user_id = u.id;

-- name: ListTokens :many
SELECT id, user_id, label, created_at, last_used_at
FROM api_tokens
WHERE user_id = $1
ORDER BY id;

-- name: DeleteToken :execrows
DELETE FROM api_tokens
WHERE id = $1 AND user_id = $2;
