-- name: InsertUser :exec
INSERT INTO user (
    provider_user_id,
    provider,
    email,
    password
) VALUES (
    ?, ?, ?, ?
);

-- name: InsertSession :exec
INSERT INTO session (
    id,
    secret_hash,
    created_at,
    provider_user_id,
    provider
) VALUEs (
    ?, ?, ?, ?, ?
);

-- name: InsertUserlessSession :exec
INSERT INTO userless_session (
    id,
    secret_hash,
    created_at
) VALUES (
    ?, ?, ?
);
