-- Tokens are now signed JWTs whose "jti" claim is api_tokens.id, so the hash column is no
-- longer needed. Tokens issued before this change can't be verified anymore and are removed.
DELETE FROM api_tokens;
ALTER TABLE api_tokens DROP COLUMN token_hash;
