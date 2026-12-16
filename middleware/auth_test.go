package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	appMiddleware "github.com/ardhisparahita/cinema-booking-api/middleware"
	appjwt "github.com/ardhisparahita/cinema-booking-api/pkg/jwt"

	"github.com/gofiber/fiber/v3"
)

const (
	authTestSecret = "test-secret-at-least-32-characters-long"
	authTestIssuer = "cinema-booking-api"
)

func newAuthTestApp(m *appjwt.Manager) *fiber.App {
	app := fiber.New()

	app.Get("/me", appMiddleware.Auth(m), func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"user_id": c.Locals(appMiddleware.UserIDKey),
			"role":    c.Locals(appMiddleware.RoleKey),
		})
	})

	app.Get("/admin", appMiddleware.Auth(m), appMiddleware.Role("admin"), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	// Role tanpa Auth: RoleKey belum pernah di-set.
	app.Get("/role-only", appMiddleware.Role("admin"), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	return app
}

func doRequest(t *testing.T, app *fiber.App, path, authHeader string) *http.Response {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, path, nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}

	return resp
}

func mustToken(t *testing.T, m *appjwt.Manager, userID uint, role string, ttl time.Duration) string {
	t.Helper()

	token, err := m.GenerateAccessToken(userID, role, ttl)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	return token
}

func TestAuth(t *testing.T) {
	m := appjwt.NewManager(authTestSecret, authTestIssuer)
	app := newAuthTestApp(m)

	valid := mustToken(t, m, 7, "user", time.Minute)
	expired := mustToken(t, m, 7, "user", -time.Minute)
	otherSecret := mustToken(t, appjwt.NewManager("another-secret-another-secret-123456", authTestIssuer), 7, "user", time.Minute)

	tests := []struct {
		name       string
		header     string
		wantStatus int
	}{
		{"no header", "", http.StatusUnauthorized},
		{"wrong scheme", "Token " + valid, http.StatusUnauthorized},
		{"scheme only", "Bearer", http.StatusUnauthorized},
		{"garbage token", "Bearer not-a-jwt", http.StatusUnauthorized},
		{"expired token", "Bearer " + expired, http.StatusUnauthorized},
		{"token signed with another secret", "Bearer " + otherSecret, http.StatusUnauthorized},
		{"valid token", "Bearer " + valid, http.StatusOK},
		{"scheme is case-insensitive", "bearer " + valid, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := doRequest(t, app, "/me", tt.header)
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}

func TestAuth_SetsLocals(t *testing.T) {
	m := appjwt.NewManager(authTestSecret, authTestIssuer)
	app := newAuthTestApp(m)

	resp := doRequest(t, app, "/me", "Bearer "+mustToken(t, m, 7, "user", time.Minute))
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	if body["user_id"] != float64(7) {
		t.Errorf("user_id = %v, want 7", body["user_id"])
	}
	if body["role"] != "user" {
		t.Errorf("role = %v, want user", body["role"])
	}
}

func TestRole(t *testing.T) {
	m := appjwt.NewManager(authTestSecret, authTestIssuer)
	app := newAuthTestApp(m)

	tests := []struct {
		name       string
		path       string
		header     string
		wantStatus int
	}{
		{"admin can access admin route", "/admin", "Bearer " + mustToken(t, m, 1, "admin", time.Minute), http.StatusOK},
		{"user is forbidden on admin route", "/admin", "Bearer " + mustToken(t, m, 2, "user", time.Minute), http.StatusForbidden},
		{"no token is unauthorized before role check", "/admin", "", http.StatusUnauthorized},
		{"role middleware without auth is forbidden", "/role-only", "", http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := doRequest(t, app, tt.path, tt.header)
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}
