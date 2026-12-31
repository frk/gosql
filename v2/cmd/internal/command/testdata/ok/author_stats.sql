-- The authors with enough posts, and their last post; not $4 or 'it''s'.
WITH totals AS (
	SELECT
		user_id,
		count(*) AS total,
		count(*) FILTER (WHERE title LIKE $1) AS matching
	FROM posts
	GROUP BY user_id
)
SELECT
	u.id,
	u.name,
	u.email,
	t.total AS posts_total,
	t.matching AS posts_matching,
	last.title AS last_title,
	u.created_at
FROM users u
JOIN totals t ON t.user_id = u.id
LEFT JOIN LATERAL (
	SELECT title FROM posts p
	WHERE p.user_id = u.id AND p.title LIKE $1 /* also used above */
	ORDER BY p.id DESC
	LIMIT 1
) last ON true
WHERE u.created_at >= $2 AND t.total >= $3
ORDER BY u.id; -- the end
