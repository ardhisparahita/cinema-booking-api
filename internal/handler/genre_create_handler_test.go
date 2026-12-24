package handler_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/request"
	"github.com/ardhisparahita/cinema-booking-api/internal/dto/response"
	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/handler"
	"github.com/ardhisparahita/cinema-booking-api/internal/service"
	"github.com/gofiber/fiber/v3"
)

// Hanya CreateGenre yang diimplementasikan (embedding interface nil).
type createGenreSvc struct {
	service.GenreService

	err error
}

func (s *createGenreSvc) CreateGenre(_ context.Context, _ request.CreateGenreRequest) (*response.GenreResponse, error) {
	if s.err != nil {
		return nil, s.err
	}

	return &response.GenreResponse{ID: 1, Name: "Action"}, nil
}

// Semua endpoint create menjawab 201. Genre dulu menjawab 200.
func TestCreateGenreHandler_Statuses(t *testing.T) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	tests := []struct {
		name       string
		body       string
		svcErr     error
		wantStatus int
	}{
		{"created", `{"name":"Action"}`, nil, http.StatusCreated},
		{"already exists", `{"name":"Action"}`, appErrors.ErrGenreAlreadyExists, http.StatusConflict},
		{"unexpected error", `{"name":"Action"}`, errors.New("db down"), http.StatusInternalServerError},
		{"validation error", `{}`, nil, http.StatusBadRequest},
		{"invalid json", `{`, nil, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			app.Post("/genres", handler.NewGenreHandler(&createGenreSvc{err: tt.svcErr}).Create)

			req := httptest.NewRequest(http.MethodPost, "/genres", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
		})
	}
}
