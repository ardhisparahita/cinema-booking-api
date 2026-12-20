package handler_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/handler"
	"github.com/ardhisparahita/cinema-booking-api/internal/service"
	"github.com/gofiber/fiber/v3"
)

// Setiap stub hanya mengimplementasikan method Delete; sisanya memakai embedding
// interface yang nil, jadi test ini tidak bergantung pada method service lainnya.

type deleteMovieSvc struct {
	service.MovieService
	err error
}

func (s *deleteMovieSvc) DeleteMovie(_ context.Context, _ uint) error { return s.err }

type deleteTheaterSvc struct {
	service.TheaterService
	err error
}

func (s *deleteTheaterSvc) DeleteTheater(_ context.Context, _ uint) error { return s.err }

type deleteStudioSvc struct {
	service.StudioService
	err error
}

func (s *deleteStudioSvc) DeleteStudio(_ context.Context, _ uint) error { return s.err }

type deleteSeatSvc struct {
	service.SeatService
	err error
}

func (s *deleteSeatSvc) DeleteSeat(_ context.Context, _ uint) error { return s.err }

type deleteShowtimeSvc struct {
	service.ShowtimeService
	err error
}

func (s *deleteShowtimeSvc) DeleteShowtime(_ context.Context, _ uint) error { return s.err }

type deleteResource struct {
	name        string
	notFoundErr error
	newApp      func(err error) *fiber.App
}

func deleteResources() []deleteResource {
	return []deleteResource{
		{
			name:        "movie",
			notFoundErr: appErrors.ErrMovieNotFound,
			newApp: func(err error) *fiber.App {
				app := fiber.New()
				app.Delete("/x/:id", handler.NewMovieHandler(&deleteMovieSvc{err: err}).Delete)
				return app
			},
		},
		{
			name:        "theater",
			notFoundErr: appErrors.ErrTheaterNotFound,
			newApp: func(err error) *fiber.App {
				app := fiber.New()
				app.Delete("/x/:id", handler.NewTheaterHandler(&deleteTheaterSvc{err: err}).Delete)
				return app
			},
		},
		{
			name:        "studio",
			notFoundErr: appErrors.ErrStudioNotFound,
			newApp: func(err error) *fiber.App {
				app := fiber.New()
				app.Delete("/x/:id", handler.NewStudioHandler(&deleteStudioSvc{err: err}).Delete)
				return app
			},
		},
		{
			name:        "seat",
			notFoundErr: appErrors.ErrSeatNotFound,
			newApp: func(err error) *fiber.App {
				app := fiber.New()
				app.Delete("/x/:id", handler.NewSeatHandler(&deleteSeatSvc{err: err}).Delete)
				return app
			},
		},
		{
			name:        "showtime",
			notFoundErr: appErrors.ErrShowtimeNotFound,
			newApp: func(err error) *fiber.App {
				app := fiber.New()
				app.Delete("/x/:id", handler.NewShowtimeHandler(&deleteShowtimeSvc{err: err}).Delete)
				return app
			},
		},
	}
}

func TestDeleteHandlers_ConflictWhenStillReferenced(t *testing.T) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	for _, res := range deleteResources() {
		cases := []struct {
			name       string
			svcErr     error
			wantStatus int
		}{
			{"deleted", nil, http.StatusOK},
			{"still referenced", appErrors.ErrResourceInUse, http.StatusConflict},
			{"still referenced, wrapped", fmt.Errorf("delete: %w", appErrors.ErrResourceInUse), http.StatusConflict},
			{"not found", res.notFoundErr, http.StatusNotFound},
			{"unexpected error stays a 500", errors.New("db down"), http.StatusInternalServerError},
		}

		for _, tc := range cases {
			t.Run(res.name+"/"+tc.name, func(t *testing.T) {
				resp, err := res.newApp(tc.svcErr).Test(httptest.NewRequest(http.MethodDelete, "/x/1", nil))
				if err != nil {
					t.Fatalf("app.Test: %v", err)
				}
				defer resp.Body.Close()

				if resp.StatusCode != tc.wantStatus {
					t.Errorf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
				}
			})
		}
	}
}

// Regression: handler seat dulu menjawab 404 untuk id yang bukan angka, berbeda dari resource lain.
func TestDeleteHandlers_InvalidIDIsABadRequest(t *testing.T) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	for _, res := range deleteResources() {
		t.Run(res.name, func(t *testing.T) {
			resp, err := res.newApp(nil).Test(httptest.NewRequest(http.MethodDelete, "/x/abc", nil))
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", resp.StatusCode)
			}
		})
	}
}
