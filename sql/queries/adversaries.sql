-- name: ShowAllAdversaries :many
SELECT * FROM adversaries
WHERE (tier = $1 OR $1 = 0) AND (type = $2 OR $2 = 'All')
ORDER BY 
CASE $3::TEXT
WHEN 'name' THEN name
WHEN 'tier' THEN tier::TEXT
WHEN 'type' THEN type
ELSE name
END ASC;