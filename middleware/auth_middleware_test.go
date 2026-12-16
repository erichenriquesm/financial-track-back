package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"financial-track/repository"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestAuthMiddlewareRejectsTokenSignedWithEmptySecretWhenJWTSecretMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("JWT_SECRET", "")

	// This token would validate if the middleware accepted an empty signing key.
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"userId": "not-reached"}).SignedString([]byte(""))
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}

	router := gin.New()
	router.Use(AuthMiddleware((*repository.UserRepository)(nil)))
	router.GET("/protected", func(c *gin.Context) { c.Status(http.StatusOK) })
	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusUnauthorized, response.Body.String())
	}
}
