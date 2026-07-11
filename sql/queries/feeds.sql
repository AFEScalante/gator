-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: DeleteFeeds :exec
DELETE FROM feeds;

-- name: GetFeeds :many
SELECT feeds.name AS feedname, feeds.url AS url, users.name AS username FROM 
feeds
LEFT JOIN users
ON feeds.user_id = users.id;

-- name: GetFeedByUrl :many
SELECT * FROM feeds WHERE url=$1;

-- name: GetFeedsByUser :many
SELECT * FROM feeds WHERE user_id=$1;
