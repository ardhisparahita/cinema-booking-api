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

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/request"
	"github.com/ardhisparahita/cinema-booking-api/internal/dto/response"
	"github.com/ardhisparahita/cinema-booking-api/internal/handler"
	"github.com/ardhisparahita/cinema-booking-api/middleware"
	"github.com/gofiber/fiber/v3"
)

type stubBookingService struct {
	listFn func(ctx context.Context, userID uint, page, limit int) ([]response.BookingResponse, int64, error)

	calls      int
	lastUserID uint
	lastPage   int
	lastLimit  int
}

func (s *stubBookingService) CreateBooking(_ context.Context, _ uint, _ request.CreateBookingRequest) (*response.BookingResponse, error) {
	return nil, errors.New("not used in this test")
}

func (s *stubBookingService) GetBookingByID(_ context.Context, _ uint, _ uint) (*response.BookingResponse, error) {
	return nil, errors.New("not used in this test")
}

func (s *stubBookingService) GetMyBookings(ctx context.Context, userID uint, page, limit int) ([]response.BookingResponse, int64, error) {
	s.calls++
	s.lastUserID = userID
	s.lastPage = page
	s.lastLimit = limit

	return s.listFn(ctx, userID, page, limit)
}

func (s *stubBookingService) CancelBooking(_ context.Context, _ uint, _ uint) error {
	return errors.New("not used in this test")
}

func (s *stubBookingService) ExpireBooking(_ context.Context) error {
	return errors.New("not used in this test")
}

// userID nil berarti request tidak terautentikasi (Locals tidak diisi).
func newMyBookingsApp(svc *stubBookingService, userID any) *fiber.App {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	h := handler.NewBookingHandler(svc)

	app := fiber.New()
	app.Get("/bookings/me", func(c fiber.Ctx) error {
		if userID != nil {
			c.Locals(middleware.UserIDKey, userID)
		}
		return c.Next()
	}, h.GetMyBookings)

	return app
}

func doMyBookings(t *testing.T, app *fiber.App, path string) (int, map[string]any) {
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

func TestMyBookingsHandler_PassesUserAndPaginationToService(t *testing.T) {
	svc := &stubBookingService{
		listFn: func(_ context.Context, _ uint, _, _ int) ([]response.BookingResponse, int64, error) {
			return []response.BookingResponse{{ID: 5, BookingCode: "BK-1"}}, 11, nil
		},
	}

	status, body := doMyBookings(t, newMyBookingsApp(svc, uint(7)), "/bookings/me?page=2&limit=5")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}

	if svc.lastUserID != 7 || svc.lastPage != 2 || svc.lastLimit != 5 {
		t.Errorf("service got userID=%d page=%d limit=%d, want userID=7 page=2 limit=5",
			svc.lastUserID, svc.lastPage, svc.lastLimit)
	}

	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("data = %#v, want an object with the list and pagination", body["data"])
	}

	pagination, ok := data["Pagination"].(map[string]any)
	if !ok {
		t.Fatalf("pagination missing in %v", data)
	}

	if pagination["page"] != float64(2) || pagination["limit"] != float64(5) ||
		pagination["total"] != float64(11) || pagination["total_pages"] != float64(3) {
		t.Errorf("unexpected pagination: %v", pagination)
	}
}

func TestMyBookingsHandler_DefaultsWhenNoQuery(t *testing.T) {
	svc := &stubBookingService{
		listFn: func(_ context.Context, _ uint, _, _ int) ([]response.BookingResponse, int64, error) {
			return []response.BookingResponse{}, 0, nil
		},
	}

	status, _ := doMyBookings(t, newMyBookingsApp(svc, uint(7)), "/bookings/me")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}

	if svc.lastPage != 1 || svc.lastLimit < 1 {
		t.Errorf("page=%d limit=%d, want page 1 and a positive default limit", svc.lastPage, svc.lastLimit)
	}
}

func TestMyBookingsHandler_Errors(t *testing.T) {
	tests := []struct {
		name       string
		userID     any
		path       string
		svcErr     error
		wantStatus int
		wantCalled bool
	}{
		{"not authenticated", nil, "/bookings/me", nil, http.StatusUnauthorized, false},
		{"non numeric page", uint(7), "/bookings/me?page=abc", nil, http.StatusBadRequest, false},
		{"non numeric limit", uint(7), "/bookings/me?limit=abc", nil, http.StatusBadRequest, false},
		{"unexpected service error", uint(7), "/bookings/me", errors.New("db down"), http.StatusInternalServerError, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubBookingService{
				listFn: func(_ context.Context, _ uint, _, _ int) ([]response.BookingResponse, int64, error) {
					return nil, 0, tt.svcErr
				},
			}

			status, _ := doMyBookings(t, newMyBookingsApp(svc, tt.userID), tt.path)

			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if (svc.calls > 0) != tt.wantCalled {
				t.Errorf("service called = %v, want %v", svc.calls > 0, tt.wantCalled)
			}
		})
	}
}
