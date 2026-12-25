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

-- name: DeleteUsers :exec

DELETE FROM users;


