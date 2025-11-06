-- name: SelectUserByProviderId :many
SELECT
    provider_user_id,
    provider,
    email,
    password
FROM
    user
WHERE
    provider_user_id = ? AND
    provider = ?;
    
-- name: SelectSessionBySessionId :many
SELECT
    id,
    secret_hash,
    created_at,
    provider_user_id,
    provider
FROM
    session
WHERE
    id = ?;

-- name: SelectSessionByProviderId :many
SELECT
    id,
    secret_hash,
    created_at,
    provider_user_id,
    provider
FROM
    session
WHERE
    provider_user_id = ? AND
    provider = ?;
    
-- name: SelectUserlessSessionById :many
SELECT
    id,
    secret_hash,
    created_at 
FROM
    userless_session
WHERE
    id = ?;
