-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (
        token,
        created_at,
        updated_at,
        user_id,
        expires_at
    )
VALUES ($1, now(), now(), $2, $3)
RETURNING *;
-- name: GetUserFromRefreshToken :one
SELECT users.*
FROM users
    INNER JOIN refresh_tokens ON refresh_tokens.user_id = users.id
WHERE 1 = 1
    AND refresh_tokens.token = $1
    AND refresh_tokens.expires_at > NOW()
    AND refresh_tokens.revoked_at IS NULL;
-- name: RenewRefreshToken :one
WITH tk AS (
    UPDATE refresh_tokens
    SET expires_at = $1,
        updated_at = NOW()
    WHERE token = $1
)
SELECT refresh_tokens.*
FROM refresh_tokens
WHERE refresh_tokens.token = $1;
-- name: RevokeRefreshToken :one
WITH tk AS (
    UPDATE refresh_tokens
    SET revoked_at = NOW(),
        updated_at = NOW()
    WHERE token = $1
)
SELECT refresh_tokens.*
FROM refresh_tokens
WHERE refresh_tokens.token = $1;