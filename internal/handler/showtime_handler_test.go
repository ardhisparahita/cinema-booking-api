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
	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/handler"
	"github.com/gofiber/fiber/v3"
)

type stubShowtimeService struct {
	listFn func(ctx context.Context, page, limit int, filter request.ShowtimeFilterRequest) ([]response.ShowtimeResponse, int64, error)

	calls      int
	lastPage   int
	lastLimit  int
	lastFilter request.ShowtimeFilterRequest
}

func (s *stubShowtimeService) CreateShowtime(_ context.Context, _ request.CreateAndUpdateShowtimeRequest) (*response.ShowtimeResponse, error) {
	return nil, errors.New("not used in this test")
}

func (s *stubShowtimeService) GetAllShowtimes(ctx context.Context, page, limit int, filter request.ShowtimeFilterRequest) ([]response.ShowtimeResponse, int64, error) {
	s.calls++
	s.lastPage = page
	s.lastLimit = limit
	s.lastFilter = filter

	return s.listFn(ctx, page, limit, filter)
}

func (s *stubShowtimeService) GetShowtimeByID(_ context.Context, _ uint) (*response.ShowtimeResponse, error) {
	return nil, errors.New("not used in this test")
}

func (s *stubShowtimeService) UpdateShowtime(_ context.Context, _ uint, _ request.CreateAndUpdateShowtimeRequest) (*response.ShowtimeResponse, error) {
	return nil, errors.New("not used in this test")
}

func (s *stubShowtimeService) DeleteShowtime(_ context.Context, _ uint) error {
	return errors.New("not used in this test")
}

func newShowtimeListApp(svc *stubShowtimeService) *fiber.App {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	h := handler.NewShowtimeHandler(svc)

	app := fiber.New()
	app.Get("/showtimes", h.GetAll)

	return app
}

func getStatus(t *testing.T, app *fiber.App, path string) int {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	return resp.StatusCode
}

func TestShowtimeListHandler_PassesQueryToService(t *testing.T) {
	svc := &stubShowtimeService{
		listFn: func(_ context.Context, _, _ int, _ request.ShowtimeFilterRequest) ([]response.ShowtimeResponse, int64, error) {
			return []response.ShowtimeResponse{}, 0, nil
		},
	}

	status := getStatus(t, newShowtimeListApp(svc), "/showtimes?movie_id=3&theater_id=2&date=2026-12-20&page=2&limit=5")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}

	if svc.lastPage != 2 || svc.lastLimit != 5 {
		t.Errorf("page=%d limit=%d, want page=2 limit=5", svc.lastPage, svc.lastLimit)
	}

	want := request.ShowtimeFilterRequest{MovieID: 3, TheaterID: 2, Date: "2026-12-20"}
	if svc.lastFilter != want {
		t.Errorf("filter = %+v, want %+v", svc.lastFilter, want)
	}
}

func TestShowtimeListHandler_WithoutQuery(t *testing.T) {
	svc := &stubShowtimeService{
		listFn: func(_ context.Context, _, _ int, _ request.ShowtimeFilterRequest) ([]response.ShowtimeResponse, int64, error) {
			return []response.ShowtimeResponse{}, 0, nil
		},
	}

	if status := getStatus(t, newShowtimeListApp(svc), "/showtimes"); status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}

	if svc.lastFilter != (request.ShowtimeFilterRequest{}) {
		t.Errorf("filter = %+v, want empty", svc.lastFilter)
	}
}

func TestShowtimeListHandler_Errors(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		svcErr     error
		wantStatus int
		wantCalled bool
	}{
		{"invalid date from service", "/showtimes?date=besok", appErrors.ErrInvalidShowtimeFilterDate, http.StatusBadRequest, true},
		{"non numeric movie_id", "/showtimes?movie_id=abc", nil, http.StatusBadRequest, false},
		{"non numeric theater_id", "/showtimes?theater_id=abc", nil, http.StatusBadRequest, false},
		{"non numeric page", "/showtimes?page=abc", nil, http.StatusBadRequest, false},
		{"unexpected service error", "/showtimes", errors.New("db down"), http.StatusInternalServerError, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubShowtimeService{
				listFn: func(_ context.Context, _, _ int, _ request.ShowtimeFilterRequest) ([]response.ShowtimeResponse, int64, error) {
					return nil, 0, tt.svcErr
				},
			}

			status := getStatus(t, newShowtimeListApp(svc), tt.path)

			if status != tt.wantStatus {
				t.Errorf("status = %d, want %d", status, tt.wantStatus)
			}
			if (svc.calls > 0) != tt.wantCalled {
				t.Errorf("service called = %v, want %v", svc.calls > 0, tt.wantCalled)
			}
		})
	}
}

// Semua endpoint list memakai kunci huruf kecil "data" dan "pagination".
func TestShowtimeListHandler_ResponseShape(t *testing.T) {
	svc := &stubShowtimeService{
		listFn: func(_ context.Context, _, _ int, _ request.ShowtimeFilterRequest) ([]response.ShowtimeResponse, int64, error) {
			return []response.ShowtimeResponse{{ID: 1}}, 11, nil
		},
	}

	resp, err := newShowtimeListApp(svc).Test(httptest.NewRequest(http.MethodGet, "/showtimes?page=2&limit=5", nil))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("data = %#v, want an object", body["data"])
	}

	if _, upper := data["Data"]; upper {
		t.Errorf("found capitalised key Data in %v", data)
	}

	if list, ok := data["data"].([]any); !ok || len(list) != 1 {
		t.Errorf("data.data = %#v, want a list with 1 item", data["data"])
	}

	pagination, ok := data["pagination"].(map[string]any)
	if !ok {
		t.Fatalf("data.pagination = %#v, want an object", data["pagination"])
	}

	if pagination["page"] != float64(2) || pagination["total"] != float64(11) || pagination["total_pages"] != float64(3) {
		t.Errorf("unexpected pagination: %v", pagination)
	}
}
