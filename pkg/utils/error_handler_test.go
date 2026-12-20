package utils

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/response"
	"github.com/gofiber/fiber/v3"
)

// Error dari middleware dan dari Fiber sendiri (route tidak ada, body terlalu besar, dan
// sebagainya) harus berbentuk sama dengan error yang dibuat handler lewat ResponseError.
func TestErrorHandler_UsesTheStandardResponseShape(t *testing.T) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler})
	app.Get("/unauthorized", func(c fiber.Ctx) error {
		return fiber.NewError(fiber.StatusUnauthorized, "token required")
	})
	app.Get("/boom", func(c fiber.Ctx) error {
		return errors.New("db password is hunter2")
	})

	tests := []struct {
		name        string
		path        string
		wantCode    int
		wantMessage string
	}{
		{"fiber error keeps its status and message", "/unauthorized", http.StatusUnauthorized, "token required"},
		{"unexpected error is a generic 500 without internal details", "/boom", http.StatusInternalServerError, "internal server error"},
		{"unknown route", "/does-not-exist", http.StatusNotFound, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := app.Test(httptest.NewRequest(http.MethodGet, tt.path, nil))
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantCode {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantCode)
			}

			var body map[string]any
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}

			if body["status"] != response.StatusError {
				t.Errorf("status field = %v, want %q (same casing as ResponseError)", body["status"], response.StatusError)
			}

			if body["code"] != float64(tt.wantCode) {
				t.Errorf("code field = %v, want %d", body["code"], tt.wantCode)
			}

			if value, present := body["data"]; !present || value != nil {
				t.Errorf("data = %v (present=%v), want the key present with null", value, present)
			}

			if tt.wantMessage != "" && body["message"] != tt.wantMessage {
				t.Errorf("message = %v, want %q", body["message"], tt.wantMessage)
			}
		})
	}
}
