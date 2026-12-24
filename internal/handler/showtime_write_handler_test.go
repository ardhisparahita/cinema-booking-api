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

// Hanya CreateShowtime dan UpdateShowtime yang diimplementasikan (embedding interface nil).
type writeShowtimeSvc struct {
	service.ShowtimeService

	err error
}

func (s *writeShowtimeSvc) CreateShowtime(_ context.Context, _ request.CreateAndUpdateShowtimeRequest) (*response.ShowtimeResponse, error) {
	if s.err != nil {
		return nil, s.err
	}

	return &response.ShowtimeResponse{ID: 1}, nil
}

func (s *writeShowtimeSvc) UpdateShowtime(_ context.Context, _ uint, _ request.CreateAndUpdateShowtimeRequest) (*response.ShowtimeResponse, error) {
	if s.err != nil {
		return nil, s.err
	}

	return &response.ShowtimeResponse{ID: 1}, nil
}

const validShowtimeBody = `{"movie_id":1,"studio_id":1,"start_time":"2030-01-01T10:00:00Z","end_time":"2030-01-01T12:00:00Z","price":35000}`

func showtimeWriteStatus(t *testing.T, svcErr error, method, path string) int {
	t.Helper()

	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	h := handler.NewShowtimeHandler(&writeShowtimeSvc{err: svcErr})

	app := fiber.New()
	app.Post("/showtimes", h.Create)
	app.Put("/showtimes/:id", h.Update)

	req := httptest.NewRequest(method, path, strings.NewReader(validShowtimeBody))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	return resp.StatusCode
}

// Regression: Create menjawab 404 untuk waktu atau harga yang tidak valid, padahal Update
// sudah menjawab 400. Keduanya harus sama.
func TestShowtimeWriteHandlers_ErrorStatuses(t *testing.T) {
	endpoints := []struct {
		name        string
		method      string
		path        string
		successCode int
	}{
		{"create", http.MethodPost, "/showtimes", http.StatusCreated},
		{"update", http.MethodPut, "/showtimes/1", http.StatusOK},
	}

	cases := []struct {
		name   string
		svcErr error
		want   func(successCode int) int
	}{
		{"success", nil, func(ok int) int { return ok }},
		{"end time not after start time", appErrors.ErrInvalidShowtimeTime, func(int) int { return http.StatusBadRequest }},
		{"price not positive", appErrors.ErrInvalidShowtimePrice, func(int) int { return http.StatusBadRequest }},
		{"start time in the past", appErrors.ErrInvalidShowtimeInPast, func(int) int { return http.StatusBadRequest }},
		{"overlapping showtime", appErrors.ErrShowtimeConflict, func(int) int { return http.StatusConflict }},
		{"movie not found", appErrors.ErrMovieNotFound, func(int) int { return http.StatusNotFound }},
		{"studio not found", appErrors.ErrStudioNotFound, func(int) int { return http.StatusNotFound }},
		{"unexpected error", errors.New("db down"), func(int) int { return http.StatusInternalServerError }},
	}

	for _, ep := range endpoints {
		for _, tc := range cases {
			t.Run(ep.name+"/"+tc.name, func(t *testing.T) {
				got := showtimeWriteStatus(t, tc.svcErr, ep.method, ep.path)
				if want := tc.want(ep.successCode); got != want {
					t.Errorf("status = %d, want %d", got, want)
				}
			})
		}
	}
}
