package auth

import (
	"errors"
	"log"

	"github.com/alexedwards/argon2id"
)

func HashPassword(password string) (string, error) {
	params := argon2id.Params{
		Memory:      32,
		Iterations:  4,
		Parallelism: 4,
		SaltLength:  16,
		KeyLength:   16,
	}

	if password == "" {
		return "", errors.New("Password can't be empty")
	}

	hash, err := argon2id.CreateHash(password, &params)
	if err != nil {
		return "", err
	}

	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	isValid, err := argon2id.ComparePasswordAndHash(password, hash)

	if err != nil {
		log.Printf("%v", err)
		return false, err
	}

	return isValid, nil
}
