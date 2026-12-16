package utils

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestGenerateTokenRequiresJWTSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", " \t ")

	if token, err := GenerateToken(uuid.New()); err == nil || token != "" {
		t.Fatalf("GenerateToken() = (%q, %v), want empty token and configuration error", token, err)
	}
}

func TestGenerateTokenUsesConfiguredJWTSecret(t *testing.T) {
	secret := "  test-signing-secret\n"
	t.Setenv("JWT_SECRET", secret)

	userID := uuid.New()
	token, err := GenerateToken(userID)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	parsed, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil || !parsed.Valid {
		t.Fatalf("token does not validate with configured secret: %v", err)
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || claims["userId"] != userID.String() {
		t.Fatalf("token userId = %v, want %s", claims["userId"], userID)
	}
	if _, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte("test-signing-secret"), nil
	}); err == nil {
		t.Fatal("token unexpectedly validates after trimming configured secret bytes")
	}
}
