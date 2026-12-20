package middleware_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	appMiddleware "github.com/ardhisparahita/cinema-booking-api/middleware"
	"github.com/gofiber/fiber/v3"
)

func okHandler(c fiber.Ctx) error {
	return c.SendStatus(fiber.StatusOK)
}

func newRateLimitApp(max int) *fiber.App {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	limit := appMiddleware.RateLimit(max, time.Minute)

	app := fiber.New()
	app.Post("/a", limit, okHandler)
	app.Post("/b", limit, okHandler)

	return app
}

func postPath(t *testing.T, app *fiber.App, path string) *http.Response {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(http.MethodPost, path, nil))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}

	return resp
}

func TestRateLimit_BlocksAfterMax(t *testing.T) {
	app := newRateLimitApp(3)

	for i := 1; i <= 3; i++ {
		resp := postPath(t, app, "/a")
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("request %d: status = %d, want 200", i, resp.StatusCode)
		}
	}

	resp := postPath(t, app, "/a")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("request 4: status = %d, want 429", resp.StatusCode)
	}

	if resp.Header.Get("Retry-After") == "" {
		t.Errorf("Retry-After header must tell the client when to retry")
	}

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	if body["code"] != float64(429) || body["status"] != "Error" {
		t.Errorf("body = %v, want the standard error shape with code 429", body)
	}
}

func TestRateLimit_CountsEachPathSeparately(t *testing.T) {
	app := newRateLimitApp(2)

	for i := 0; i < 3; i++ {
		resp := postPath(t, app, "/a")
		resp.Body.Close()
	}

	resp := postPath(t, app, "/b")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("/b status = %d, want 200 because /a exhausted only its own budget", resp.StatusCode)
	}
}

func newCORSApp(origins []string) *fiber.App {
	app := fiber.New()
	app.Use(appMiddleware.CORS(origins))
	app.Get("/x", okHandler)
	app.Post("/x", okHandler)

	return app
}

func doWithOrigin(t *testing.T, app *fiber.App, method, origin string, extra map[string]string) *http.Response {
	t.Helper()

	req := httptest.NewRequest(method, "/x", strings.NewReader(""))
	req.Header.Set("Origin", origin)

	for k, v := range extra {
		req.Header.Set(k, v)
	}

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}

	return resp
}

func TestCORS_AllowedOrigin(t *testing.T) {
	app := newCORSApp([]string{"http://localhost:5173"})

	resp := doWithOrigin(t, app, http.MethodGet, "http://localhost:5173", nil)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Errorf("Access-Control-Allow-Origin = %q, want the request origin", got)
	}
}

func TestCORS_PreflightForAuthorizedRequest(t *testing.T) {
	app := newCORSApp([]string{"http://localhost:5173"})

	resp := doWithOrigin(t, app, http.MethodOptions, "http://localhost:5173", map[string]string{
		"Access-Control-Request-Method":  "POST",
		"Access-Control-Request-Headers": "authorization,content-type",
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", resp.StatusCode)
	}

	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Errorf("Access-Control-Allow-Origin = %q, want the request origin", got)
	}

	if got := strings.ToLower(resp.Header.Get("Access-Control-Allow-Headers")); !strings.Contains(got, "authorization") {
		t.Errorf("Access-Control-Allow-Headers = %q, must allow the Authorization header", got)
	}
}

func TestCORS_UnknownOriginGetsNoCORSHeaders(t *testing.T) {
	app := newCORSApp([]string{"http://localhost:5173"})

	resp := doWithOrigin(t, app, http.MethodGet, "https://evil.example.com", nil)
	defer resp.Body.Close()

	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want none for an origin that is not allowed", got)
	}
}

// Regression: middleware cors bawaan Fiber memakai "*" kalau daftar origin kosong.
func TestCORS_EmptyListNeverFallsBackToWildcard(t *testing.T) {
	app := newCORSApp(nil)

	resp := doWithOrigin(t, app, http.MethodGet, "http://localhost:5173", nil)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 (the middleware must not block the request itself)", resp.StatusCode)
	}

	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want none when no origin is configured", got)
	}
}
