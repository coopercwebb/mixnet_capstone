package auth

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Shared Secret for HMAC signing
// In production, load from a secure secret manager.
var jwtSecret = []byte(getSecret())

func getSecret() string {
	s := os.Getenv("AUTH_SECRET")
	if s == "" {
		return "default-insecure-secret-for-demo"
	}
	return s
}

type Claims struct {
	PubKey string `json:"pub"`
	jwt.RegisteredClaims
}

// GenerateToken creates a signed JWT for a user's Public Key
func GenerateToken(pubKey string) (string, error) {
	claims := Claims{
		PubKey: pubKey,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)), // 15 Minutes
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "mini-mix-auth",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// ValidateToken parses and verifies a JWT string
func ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token claims")
}
