package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		Subject:   userID.String(),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
	})

	signedToken, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", nil
	}
	return signedToken, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.Nil, err
	}

	id, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.Nil, err
	}

	parsedID, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil, err
	}
	return parsedID, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	_, exists := headers["Authorization"]
	if !exists {
		return "", errors.New("header required not found")
	}
	token := headers["Authorization"]
	joinedToken := strings.Join(token, "")
	trimOffHeader := strings.TrimPrefix(joinedToken, "Bearer")
	cleanedToken := strings.TrimSpace(trimOffHeader)
	return cleanedToken, nil
}

func MakeRefreshToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func GetAPIKey(headers http.Header) (string, error) {
	_, exists := headers["Authorization"]

	if !exists {
		return "", errors.New("required header doesn't exist")
	}

	token := headers["Authorization"]
	joinedtoken := strings.Join(token, "")
	trimOffHeader := strings.TrimPrefix(joinedtoken, "ApiKey")
	cleanedToken := strings.TrimSpace(trimOffHeader)
	return cleanedToken, nil
}
