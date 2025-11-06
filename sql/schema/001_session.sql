-- +goose Up
CREATE TABLE user (
    provider_user_id TEXT    NOT NULL,
    provider         INTEGER NOT NULL,
    email            TEXT    NOT NULL,
    password         TEXT    NOT NULL,
    PRIMARY KEY (provider_user_id, provider)
);

CREATE TABLE session (
    id                  TEXT    NOT NULL PRIMARY KEY,
    secret_hash         BLOB    NOT NULL,
    created_at          INTEGER NOT NULL,
    provider_user_id    TEXT    NOT NULL,
    provider            INTEGER NOT NULL,
    FOREIGN KEY (provider_user_id, provider) REFERENCES user(provider_user_id, provider)
) STRICT; -- STRICT is an SQLite-specific feature that prevents type coercion

CREATE TABLE userless_session (
    id                  TEXT    NOT NULL PRIMARY KEY,
    secret_hash         BLOB    NOT NULL,
    created_at          INTEGER NOT NULL
) STRICT; -- STRICT is an SQLite-specific feature that prevents type coercion

-- +goose Down
DROP TABLE userless_session;
