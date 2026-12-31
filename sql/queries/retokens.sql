-- name: MakeRefreshToken :one
INSERT INTO refresh_tokens (token, created_at, updated_at, expires_at, user_id)
VALUES (
    $1,
    NOW(),
    NOW(),
    (NOW() + INTERVAL '60 days'),
    $2
)
RETURNING *;

-- name: DoesTokenExist :one
SELECT EXISTS (
    SELECT 1 FROM refresh_tokens WHERE token = $1
);

-- name: UpdateToken :exec
UPDATE refresh_tokens
    SET updated_at = NOW(),
        revoked_at = NOW()
WHERE
    token = $1;
    
-- name: GetUserWithToken :one
SELECT 
    rt.token,
    rt.created_at,
    rt.expires_at,
    u.id AS users_id,
    u.is_chirpy_red
FROM refresh_tokens rt
INNER JOIN users u ON rt.user_id = u.id
    WHERE token = $1
    AND rt.expires_at > NOW()
    AND rt.revoked_at IS NULL;