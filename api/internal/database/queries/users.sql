-- name: CreateUser :one
INSERT INTO users (name) VALUES ($1)
RETURNING *;

-- name: GetUserByName :one
SELECT * FROM users
WHERE name = $1;

-- name: ListUsers :many
SELECT
  u.id,
  u.name,
  u.created_at,
  (SELECT count(*) FROM words w WHERE w.user_id = u.id AND w.deleted_at IS NULL)::bigint AS word_count,
  (SELECT count(*) FROM api_tokens t WHERE t.user_id = u.id)::bigint AS token_count
FROM users u
ORDER BY u.id;

-- name: DeleteUser :execrows
-- Also deletes the user's tokens and words (ON DELETE CASCADE).
DELETE FROM users
WHERE id = $1;
