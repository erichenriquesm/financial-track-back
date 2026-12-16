package config

import (
	"errors"
	"os"
	"strings"
)

// JWTSecret returns the configured signing key, rejecting missing or whitespace-only values.
func JWTSecret() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")
	if strings.TrimSpace(secret) == "" {
		return nil, errors.New("JWT_SECRET must be set")
	}
	return []byte(secret), nil
}
