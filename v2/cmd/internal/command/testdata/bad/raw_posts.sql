

-- é: the ids
SELECT id
FROM posts
WHERE user_id = $1
AND titel IS NULL
ORDER BY id;
