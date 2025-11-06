-- name: DeleteUserByProviderId :exec
DELETE FROM
    user
WHERE
    provider_user_id = ? AND
    provider = ?;

-- name: DeleteSessionBySessionId :exec
DELETE FROM
    session
WHERE
    id = ?;

-- name: DeleteSessionByProviderId :exec
DELETE FROM
    session
WHERE
    provider_user_id = ? AND
    provider = ?;

-- name: DeleteUserlessSessionById :exec
DELETE FROM
    userless_session
WHERE
    id = ?;
