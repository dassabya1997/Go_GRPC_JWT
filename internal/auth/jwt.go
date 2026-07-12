package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// secretKey is used to sign tokens. In production: load from env variable, never hardcode.
var secretKey = []byte("my-super-secret-key-change-in-production")

// Claims defines what we store inside the token.
// jwt.RegisteredClaims adds standard fields like ExpiresAt, IssuedAt.
type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// GenerateToken creates a signed JWT string for a given username.
// The token expires in 1 hour.
func GenerateToken(username string) (string, error) {
	claims := &Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// Create the token using HMAC-SHA256 signing method
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign and return the string
	return token.SignedString(secretKey)
}

// ValidateToken parses a JWT string and returns the claims if valid.
func ValidateToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		// Make sure the algorithm is what we expect
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secretKey, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}