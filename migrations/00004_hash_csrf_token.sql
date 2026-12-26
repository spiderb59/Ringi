-- +goose Up
-- Hash CSRF synchronizer tokens at rest (SHA-256 with domain separation) so a
-- database dump never exposes usable CSRF tokens alongside session records.
ALTER TABLE sessions
    ADD COLUMN csrf_token_hash BYTEA;

UPDATE sessions
SET csrf_token_hash = sha256(convert_to('ringi:csrf:v1:' || csrf_token, 'UTF8'));

ALTER TABLE sessions
    ALTER COLUMN csrf_token_hash SET NOT NULL;

ALTER TABLE sessions
    ADD CONSTRAINT chk_sessions_csrf_token_hash_len CHECK (octet_length(csrf_token_hash) = 32);

ALTER TABLE sessions
    DROP COLUMN csrf_token;

-- +goose Down
ALTER TABLE sessions
    ADD COLUMN csrf_token TEXT NOT NULL DEFAULT '';

ALTER TABLE sessions
    DROP CONSTRAINT IF EXISTS chk_sessions_csrf_token_hash_len;

ALTER TABLE sessions
    DROP COLUMN csrf_token_hash;
