-- Foreign7 sync API schema.
--
-- The API stores only the user's own data (word list, notes, counters). It never stores
-- dictionary content (definitions, examples, audio): every client fetches that itself.

CREATE TABLE users (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name       text NOT NULL UNIQUE CHECK (name ~ '^[a-z0-9_-]{1,32}$'),
  created_at timestamptz NOT NULL DEFAULT now()
);

-- Bearer tokens. Only the SHA-256 of a token is stored; the token itself is shown once.
CREATE TABLE api_tokens (
  id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id      bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  token_hash   bytea NOT NULL UNIQUE,
  label        text NOT NULL DEFAULT '',
  created_at   timestamptz NOT NULL DEFAULT now(),
  last_used_at timestamptz
);

CREATE INDEX api_tokens_user ON api_tokens (user_id);

-- Every change to a word takes the next value; clients pull changes "since version N".
CREATE SEQUENCE word_version_seq;

CREATE TABLE words (
  user_id    bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  word       text NOT NULL,                  -- normalized lookup query, e.g. "give up"
  headword   text NOT NULL DEFAULT '',
  levels     text[] NOT NULL DEFAULT '{}',   -- CEFR levels, e.g. {B1,B2}
  lookups    integer NOT NULL DEFAULT 1,
  note       text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL,
  updated_at timestamptz NOT NULL,           -- client clock; last write wins
  deleted_at timestamptz,                    -- tombstone, so deletions sync too
  version    bigint NOT NULL DEFAULT nextval('word_version_seq'),
  PRIMARY KEY (user_id, word)
);

CREATE INDEX words_user_version ON words (user_id, version);
