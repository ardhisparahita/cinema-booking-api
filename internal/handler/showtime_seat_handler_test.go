package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/response"
	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/handler"
	"github.com/gofiber/fiber/v3"
)

type stubSeatAvailabilityService struct {
	fn         func(ctx context.Context, showtimeID uint) (*response.ShowtimeSeatsResponse, error)
	calls      int
	lastShowID uint
}

func (s *stubSeatAvailabilityService) GetShowtimeSeats(ctx context.Context, showtimeID uint) (*response.ShowtimeSeatsResponse, error) {
	s.calls++
	s.lastShowID = showtimeID
	return s.fn(ctx, showtimeID)
}

func newShowtimeSeatApp(svc *stubSeatAvailabilityService) *fiber.App {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	h := handler.NewShowtimeSeatHandler(svc)

	app := fiber.New()
	app.Get("/showtimes/:id/seats", h.GetSeats)

	return app
}

func doSeatsRequest(t *testing.T, app *fiber.App, path string) (int, map[string]any) {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	var decoded map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		t.Fatalf("decode response body: %v", err)
	}

	return resp.StatusCode, decoded
}

func TestShowtimeSeatHandler_Success(t *testing.T) {
	svc := &stubSeatAvailabilityService{
		fn: func(_ context.Context, id uint) (*response.ShowtimeSeatsResponse, error) {
			return &response.ShowtimeSeatsResponse{
				ShowtimeID: id,
				StudioID:   3,
				Summary:    response.SeatAvailabilitySummary{Total: 1, Available: 1},
				Seats: []response.SeatAvailabilityResponse{
					{SeatID: 1, RowLabel: "A", ColNumber: 1, SeatType: "regular", Status: response.SeatStatusAvailable},
				},
			}, nil
		},
	}

	status, body := doSeatsRequest(t, newShowtimeSeatApp(svc), "/showtimes/10/seats")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}

	if svc.lastShowID != 10 {
		t.Errorf("service called with showtime %d, want 10", svc.lastShowID)
	}

	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("data = %#v, want object", body["data"])
	}

	if data["showtime_id"] != float64(10) {
		t.Errorf("showtime_id = %v, want 10", data["showtime_id"])
	}

	seats, ok := data["seats"].([]any)
	if !ok || len(seats) != 1 {
		t.Fatalf("seats = %#v, want 1 item", data["seats"])
	}

	first := seats[0].(map[string]any)
	if first["status"] != "available" || first["row_label"] != "A" {
		t.Errorf("unexpected seat: %v", first)
	}
}

func TestShowtimeSeatHandler_Errors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		svcErr     error
		wantStatus int
		wantCalled bool
	}{
		{"invalid id", "/showtimes/abc/seats", nil, http.StatusBadRequest, false},
		{"negative id", "/showtimes/-1/seats", nil, http.StatusBadRequest, false},
		{"showtime not found", "/showtimes/99/seats", appErrors.ErrShowtimeNotFound, http.StatusNotFound, true},
		{"unexpected error", "/showtimes/10/seats", errors.New("db down"), http.StatusInternalServerError, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubSeatAvailabilityService{
				fn: func(_ context.Context, _ uint) (*response.ShowtimeSeatsResponse, error) {
					return nil, tt.svcErr
				},
			}

			status, _ := doSeatsRequest(t, newShowtimeSeatApp(svc), tt.path)

			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if (svc.calls > 0) != tt.wantCalled {
				t.Errorf("service called = %v, want %v", svc.calls > 0, tt.wantCalled)
			}
		})
	}
}
