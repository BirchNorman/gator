-- name: CreatePost :exec
INSERT INTO posts (id, created_at, updated_at, title, url, description, published_at, feed_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetPostsForUser :many
WITH user_feeds AS (
    SELECT feed_id FROM feed_follows WHERE user_id = $1
)
SELECT posts.*, user_feeds.feed_id 
FROM posts INNER JOIN user_feeds ON posts.feed_id = user_feeds.feed_id
ORDER BY created_at DESC
LIMIT $2;