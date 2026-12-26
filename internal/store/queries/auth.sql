-- name: CreateWebAuthnCredential :one
INSERT INTO webauthn_credentials (
    id,
    user_id,
    credential_id,
    public_key,
    sign_count,
    aaguid,
    attestation_type,
    transports,
    backup_eligible,
    backup_state,
    label
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING id, user_id, credential_id, public_key, sign_count, aaguid, attestation_type, transports, backup_eligible, backup_state, label, last_used_at, created_at, updated_at;

-- name: GetWebAuthnCredentialByIDForUser :one
SELECT id, user_id, credential_id, public_key, sign_count, aaguid, attestation_type, transports, backup_eligible, backup_state, label, last_used_at, created_at, updated_at
FROM webauthn_credentials
WHERE id = $1
  AND user_id = $2;

-- name: GetWebAuthnCredentialByCredentialID :one
SELECT id, user_id, credential_id, public_key, sign_count, aaguid, attestation_type, transports, backup_eligible, backup_state, label, last_used_at, created_at, updated_at
FROM webauthn_credentials
WHERE credential_id = $1;

-- name: ListWebAuthnCredentialsByUser :many
SELECT id, user_id, credential_id, public_key, sign_count, aaguid, attestation_type, transports, backup_eligible, backup_state, label, last_used_at, created_at, updated_at
FROM webauthn_credentials
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: CountWebAuthnCredentialsByUser :one
SELECT count(*)
FROM webauthn_credentials
WHERE user_id = $1;

-- name: UpdateWebAuthnCredentialLabelForUser :one
UPDATE webauthn_credentials
SET label = $3,
    updated_at = now()
WHERE id = $1
  AND user_id = $2
RETURNING id, user_id, label, updated_at;

-- name: UpdateWebAuthnCredentialOnLogin :execrows
UPDATE webauthn_credentials
SET sign_count = $2,
    backup_state = $3,
    last_used_at = $4,
    updated_at = now()
WHERE id = $1
  AND ((sign_count = 0 AND $2 = 0) OR sign_count < $2);

-- name: CountWebAuthnCredentialsByUsers :many
SELECT user_id, count(*) AS passkey_count
FROM webauthn_credentials
WHERE user_id = ANY(sqlc.arg(user_ids)::uuid[])
GROUP BY user_id;

-- name: DeleteWebAuthnCredentialForUser :execrows
DELETE FROM webauthn_credentials
WHERE id = $1
  AND user_id = $2;

-- name: DeleteAllWebAuthnCredentialsForUser :execrows
DELETE FROM webauthn_credentials
WHERE user_id = $1;

-- name: CreateAuthChallenge :one
INSERT INTO auth_challenges (
    id,
    user_id,
    kind,
    token_hash,
    otp_hash,
    ceremony_data,
    max_attempts,
    last_sent_at,
    expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING id, user_id, kind, token_hash, otp_hash, ceremony_data, attempts, max_attempts, resend_count, last_sent_at, expires_at, consumed_at, created_at;

-- name: GetAuthChallengeByTokenHash :one
SELECT id, user_id, kind, token_hash, otp_hash, ceremony_data, attempts, max_attempts, resend_count, last_sent_at, expires_at, consumed_at, created_at
FROM auth_challenges
WHERE token_hash = $1;

-- name: GetLatestActiveAuthChallengeForUser :one
SELECT id, user_id, kind, token_hash, otp_hash, ceremony_data, attempts, max_attempts, resend_count, last_sent_at, expires_at, consumed_at, created_at
FROM auth_challenges
WHERE user_id = $1
  AND kind = $2
  AND consumed_at IS NULL
ORDER BY created_at DESC
LIMIT 1;

-- name: GetAuthChallengeStateByID :one
SELECT consumed_at, expires_at, attempts, max_attempts
FROM auth_challenges
WHERE id = $1;

-- name: IncrementAuthChallengeAttempts :one
UPDATE auth_challenges
SET attempts = attempts + 1
WHERE id = $1
  AND consumed_at IS NULL
  AND expires_at > now()
  AND attempts < max_attempts
RETURNING attempts, max_attempts;

-- name: RotateEmailOTPChallenge :one
UPDATE auth_challenges
SET otp_hash = $2,
    attempts = 0,
    resend_count = resend_count + 1,
    last_sent_at = $3,
    expires_at = $4
WHERE id = $1
  AND kind = 'email_otp'
  AND consumed_at IS NULL
RETURNING id, user_id, kind, resend_count, last_sent_at, expires_at;

-- name: ConsumeAuthChallenge :execrows
UPDATE auth_challenges
SET consumed_at = now()
WHERE id = $1
  AND consumed_at IS NULL
  AND expires_at > now()
  AND attempts <= max_attempts;

-- name: ConsumeActiveAuthChallengesForUser :execrows
UPDATE auth_challenges
SET consumed_at = now()
WHERE user_id = $1
  AND kind = $2
  AND consumed_at IS NULL;

-- name: CreateSession :one
INSERT INTO sessions (
    id,
    user_id,
    token_hash,
    csrf_token_hash,
    auth_method,
    user_agent,
    ip_address,
    expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING id, user_id, token_hash, csrf_token_hash, auth_method, user_agent, ip_address, last_seen_at, expires_at, revoked_at, created_at;

-- name: GetActiveSessionByTokenHash :one
SELECT s.id, s.user_id, s.token_hash, s.csrf_token_hash, s.auth_method, s.user_agent, s.ip_address, s.last_seen_at, s.expires_at, s.revoked_at, s.created_at
FROM sessions AS s
JOIN users AS u ON u.id = s.user_id
WHERE s.token_hash = $1
  AND s.revoked_at IS NULL
  AND s.expires_at > now()
  AND u.is_active = true;

-- name: GetSessionWithUserStatusByTokenHash :one
SELECT s.id, s.user_id, s.token_hash, s.csrf_token_hash, s.auth_method, s.user_agent, s.ip_address, s.last_seen_at, s.expires_at, s.revoked_at, s.created_at, u.is_active AS user_is_active
FROM sessions AS s
JOIN users AS u ON u.id = s.user_id
WHERE s.token_hash = $1;

-- name: TouchSession :exec
UPDATE sessions
SET last_seen_at = now()
WHERE id = $1
  AND revoked_at IS NULL;

-- name: RevokeSession :execrows
UPDATE sessions
SET revoked_at = now()
WHERE id = $1
  AND revoked_at IS NULL;

-- name: RevokeAllUserSessions :execrows
UPDATE sessions
SET revoked_at = now()
WHERE user_id = $1
  AND revoked_at IS NULL;

-- name: RevokeOtherUserSessions :execrows
UPDATE sessions
SET revoked_at = now()
WHERE user_id = $1
  AND id <> $2
  AND revoked_at IS NULL;

-- name: GetAuthThrottle :one
SELECT scope, key_hash, failures, window_start, locked_until
FROM auth_throttles
WHERE scope = $1
  AND key_hash = $2;

-- name: RecordAuthThrottleFailure :one
INSERT INTO auth_throttles (scope, key_hash, failures, window_start, locked_until)
VALUES (
    $1,
    $2,
    1,
    $3,
    CASE WHEN 1 >= sqlc.arg(max_failures)::int THEN sqlc.arg(lock_until)::timestamptz ELSE NULL END
)
ON CONFLICT (scope, key_hash) DO UPDATE
SET failures = CASE
        WHEN auth_throttles.window_start <= sqlc.arg(window_cutoff)::timestamptz THEN 1
        ELSE auth_throttles.failures + 1
    END,
    window_start = CASE
        WHEN auth_throttles.window_start <= sqlc.arg(window_cutoff)::timestamptz THEN $3
        ELSE auth_throttles.window_start
    END,
    locked_until = CASE
        WHEN auth_throttles.window_start <= sqlc.arg(window_cutoff)::timestamptz THEN
            CASE WHEN 1 >= sqlc.arg(max_failures)::int THEN sqlc.arg(lock_until)::timestamptz ELSE NULL END
        WHEN auth_throttles.failures + 1 >= sqlc.arg(max_failures)::int THEN sqlc.arg(lock_until)::timestamptz
        ELSE NULL
    END
RETURNING failures, locked_until;

-- name: ResetAuthThrottle :exec
DELETE FROM auth_throttles
WHERE scope = $1
  AND key_hash = $2;
