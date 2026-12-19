package handler_test

import (
	"context"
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
	"github.com/ardhisparahita/cinema-booking-api/middleware"
	"github.com/gofiber/fiber/v3"
)

// Embedding interface: hanya CreateBooking yang diimplementasikan, jadi test ini
// tidak bergantung pada signature method booking lainnya.
type stubCreateBookingService struct {
	service.BookingService

	createFn func(ctx context.Context, userID uint, req request.CreateBookingRequest) (*response.BookingResponse, error)
	calls    int
}

func (s *stubCreateBookingService) CreateBooking(ctx context.Context, userID uint, req request.CreateBookingRequest) (*response.BookingResponse, error) {
	s.calls++
	return s.createFn(ctx, userID, req)
}

func newCreateBookingApp(svc *stubCreateBookingService) *fiber.App {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	h := handler.NewBookingHandler(svc)

	app := fiber.New()
	app.Post("/bookings", func(c fiber.Ctx) error {
		c.Locals(middleware.UserIDKey, uint(7))
		return c.Next()
	}, h.Create)

	return app
}

func postCreateBooking(t *testing.T, app *fiber.App, body string) int {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/bookings", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	return resp.StatusCode
}

func TestCreateBookingHandler_NewRules(t *testing.T) {
	const body = `{"showtime_id": 2, "seat_ids": [1, 2]}`

	tests := []struct {
		name       string
		svcErr     error
		wantStatus int
	}{
		{"success", nil, http.StatusCreated},
		{"booking closed is a conflict", appErrors.ErrBookingClosed, http.StatusConflict},
		{"too many seats is a bad request", appErrors.ErrTooManySeats, http.StatusBadRequest},
		{"existing mapping: showtime finished", appErrors.ErrShowtimeFinished, http.StatusConflict},
		{"existing mapping: seat already booked", appErrors.ErrSeatAlreadyBooked, http.StatusConflict},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubCreateBookingService{
				createFn: func(_ context.Context, _ uint, _ request.CreateBookingRequest) (*response.BookingResponse, error) {
					if tt.svcErr != nil {
						return nil, tt.svcErr
					}
					return &response.BookingResponse{ID: 1}, nil
				},
			}

			if status := postCreateBooking(t, newCreateBookingApp(svc), body); status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}

			if svc.calls != 1 {
				t.Errorf("service called %d times, want 1", svc.calls)
			}
		})
	}
}
