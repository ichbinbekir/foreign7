-- name: ListWordChanges :many
-- Changes (including tombstones) after a version, oldest first.
SELECT * FROM words
WHERE user_id = @user_id AND version > @since
ORDER BY version
LIMIT @max_rows;

-- name: GetWord :one
SELECT * FROM words
WHERE user_id = $1 AND word = $2;

-- name: UpsertWord :one
-- Last write wins: an older updated_at than the stored one is ignored (no row returned).
INSERT INTO words (user_id, word, headword, levels, lookups, note, created_at, updated_at)
VALUES (@user_id, @word, @headword, @levels, @lookups, @note, @created_at, @updated_at)
ON CONFLICT (user_id, word) DO UPDATE SET
  headword   = excluded.headword,
  levels     = excluded.levels,
  lookups    = excluded.lookups,
  note       = excluded.note,
  created_at = LEAST(words.created_at, excluded.created_at),
  updated_at = excluded.updated_at,
  deleted_at = NULL,
  version    = nextval('word_version_seq')
WHERE words.updated_at <= excluded.updated_at
RETURNING *;

-- name: DeleteWord :execrows
-- Turns a live word into a tombstone. Already deleted or unknown words are left alone.
UPDATE words SET
  deleted_at = now(),
  updated_at = GREATEST(updated_at, now()),
  version    = nextval('word_version_seq')
WHERE user_id = $1 AND word = $2 AND deleted_at IS NULL;
