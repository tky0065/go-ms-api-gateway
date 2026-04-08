package middleware_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"io"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tky0065/go-ms-api-gateway/internal/middleware"
)

// setupRSAKeys generates a temporary RSA key pair written to temp PEM files.
// Returns (privatKey, publicKeyFilePath). The caller must clean up the file.
func setupRSAKeys(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	// Write public key to a temp file.
	pubFile, err := os.CreateTemp(t.TempDir(), "public-*.pem")
	require.NoError(t, err)

	pubBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	require.NoError(t, err)

	err = pem.Encode(pubFile, &pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})
	require.NoError(t, err)
	pubFile.Close()

	return privateKey, pubFile.Name()
}

func makeToken(t *testing.T, key *rsa.PrivateKey, userID string, exp time.Time) string {
	t.Helper()
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   "test@example.com",
		"exp":     exp.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := token.SignedString(key)
	require.NoError(t, err)
	return signed
}

func TestJWTProtected_ValidToken(t *testing.T) {
	privKey, pubPath := setupRSAKeys(t)

	app := fiber.New()
	app.Use(middleware.JWTProtected(pubPath))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"user_id": c.Locals("userID"),
			"x_user": c.Get("X-User-ID"),
		})
	})

	token := makeToken(t, privKey, "user-123", time.Now().Add(time.Hour))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "user-123")
}

func TestJWTProtected_MissingHeader(t *testing.T) {
	_, pubPath := setupRSAKeys(t)

	app := fiber.New()
	app.Use(middleware.JWTProtected(pubPath))
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendStatus(200) })

	req := httptest.NewRequest("GET", "/test", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestJWTProtected_ExpiredToken(t *testing.T) {
	privKey, pubPath := setupRSAKeys(t)

	app := fiber.New()
	app.Use(middleware.JWTProtected(pubPath))
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendStatus(200) })

	token := makeToken(t, privKey, "user-123", time.Now().Add(-time.Hour)) // expired

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestJWTProtected_InvalidToken(t *testing.T) {
	_, pubPath := setupRSAKeys(t)

	app := fiber.New()
	app.Use(middleware.JWTProtected(pubPath))
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendStatus(200) })

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer not.a.valid.token")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestJWTProtected_MalformedBearerScheme(t *testing.T) {
	_, pubPath := setupRSAKeys(t)

	app := fiber.New()
	app.Use(middleware.JWTProtected(pubPath))
	app.Get("/test", func(c *fiber.Ctx) error { return c.SendStatus(200) })

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Token sometoken") // not "Bearer"

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}
