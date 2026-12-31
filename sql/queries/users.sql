-- name: CreateUser :one

INSERT INTO users (id, created_at, updated_at, hashed_password, email)
VALUES (
	GEN_RANDOM_UUID(),
	NOW(),
	NOW(),
	$1,
	$2
)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE email = $1;

-- name: UpdateUser :exec
UPDATE users 
	SET
	    email = $1,
		hashed_password = $2,
	    updated_at = NOW()
WHERE
	id = $3;

-- name: UpgradeUser :execrows
UPDATE users
	SET is_chirpy_red = true
WHERE
	id = $1;

-- name: DeleteUsers :exec
DELETE FROM users;

