-- name: CreateToken :one
INSERT INTO api_tokens (user_id, label)
VALUES ($1, $2)
RETURNING *;

-- name: AuthenticateToken :one
-- Resolves a verified JWT (sub = user id, jti = token id) to its user and records the use.
-- No row means the token was revoked or its user deleted.
WITH t AS (
  UPDATE api_tokens AS tok SET last_used_at = now()
  WHERE tok.id = @token_id AND tok.user_id = @user_id
  RETURNING tok.user_id
)
SELECT u.id, u.name, u.created_at
FROM users u
JOIN t ON t.user_id = u.id;

-- name: ListTokens :many
SELECT * FROM api_tokens
WHERE user_id = $1
ORDER BY id;

-- name: DeleteToken :execrows
DELETE FROM api_tokens
WHERE id = $1 AND user_id = $2;
