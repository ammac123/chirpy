-- name: CreateUser :one
INSERT INTO users (
        id,
        created_at,
        updated_at,
        email,
        hashed_password
    )
VALUES (gen_random_uuid(), now(), now(), $1, $2)
RETURNING *;
-- name: ResetUsers :exec
DELETE FROM users
WHERE 1 = 1;
-- name: GetUser :one
SELECT *
FROM users
WHERE users.email = $1;
-- name: GetUserByID :one
SELECT *
FROM users
WHERE users.id = $1;
-- name: UpdateUser :exec
UPDATE users
SET email = $2,
    hashed_password = $3,
    updated_at = NOW()
WHERE id = $1;
-- name: UpgradeUserChirpyRed :exec
UPDATE users
SET is_chirpy_red = TRUE
WHERE id = $1;