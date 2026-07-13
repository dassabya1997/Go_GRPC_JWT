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
	Username string `json:"username"` // custom claim — who this token belongs to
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
	// jwt.ParseWithClaims does three things in one call:
    //   A) Base64-decodes the three JWT segments (header.payload.signature)
    //   B) Calls the keyfunc below to get the expected secret key
    //   C) Verifies the HMAC-SHA256 signature using that key
    //   D) Checks standard claims: ExpiresAt, IssuedAt (via RegisteredClaims)
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		// Algorithm guard — ensure HS256 was used.
        // Prevents "alg:none" attacks where attacker sends unsigned token.
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		// Return the same secret key that was used in GenerateToken.
        // Library recomputes HMAC and compares — mismatch → error.
		return secretKey, nil
	})
	if err != nil {
		return nil, err
	}

	// Double-check: assert Claims type and token.Valid flag.
    // token.Valid is set to true only if all checks above passed.
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil // success — caller gets {Username:"admin", ExpiresAt:...}
}