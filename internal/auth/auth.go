package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func HashPassword(password string) (string, error) {
	return argon2id.CreateHash(password, argon2id.DefaultParams)
}

func CheckPassword(password, hash string) (bool, error) {
	valid, _, err := argon2id.CheckHash(password, hash)
	return valid, err
}

func MakeJWT(user uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	UTCNow := time.Now().UTC()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(UTCNow),
		ExpiresAt: jwt.NewNumericDate(UTCNow.Add(expiresIn)),
		Subject:   user.String(),
	})
	return token.SignedString([]byte(tokenSecret))
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.UUID{}, err
	}
	userID, err := token.Claims.GetSubject()
	if err != nil {
		return uuid.UUID{}, err
	}
	return uuid.Parse(userID)
}

func GetBearerToken(headers http.Header) (string, error) {
	bearerToken := headers.Get("Authorization")
	if !strings.HasPrefix(bearerToken, "Bearer ") {
		return "", fmt.Errorf("Invalid auth token")
	}
	tokenString := strings.TrimPrefix(bearerToken, "Bearer ")
	return tokenString, nil
}

func MakeRefreshToken() string {
	rawToken := make([]byte, 32)
	rand.Read(rawToken)
	return hex.EncodeToString(rawToken)
}

func GetAPIKey(headers http.Header) (string, error) {
	apiKey := headers.Get("Authorization")
	if !strings.HasPrefix(apiKey, "ApiKey ") {
		return "", fmt.Errorf("Invalid api key")
	}
	keyString := strings.TrimPrefix(apiKey, "ApiKey ")
	return keyString, nil
}
