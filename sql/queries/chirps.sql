-- name: CreateChirp :one
INSERT INTO chirps(id, created_at, updated_at, body, user_id)
VALUES (gen_random_uuid(), now(), now(), $1, $2)
RETURNING *;
-- name: GetAllChirps :many
SELECT *
FROM chirps
WHERE (
        sqlc.narg('id')::uuid IS NULL
        OR user_id = sqlc.narg('id')::uuid
    )
ORDER BY created_at ASC;
-- name: GetChirp :one
SELECT *
FROM chirps
WHERE chirps.id = $1;
-- name: GetChirpsFromUser :many
SELECT *
FROM chirps
WHERE user_id = $1
ORDER BY created_at ASC;
-- name: DeleteChirp :exec
DELETE FROM chirps
WHERE id = $1
    AND user_id = $2;