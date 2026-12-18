package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/models"
	"github.com/ardhisparahita/cinema-booking-api/internal/repository"
	"github.com/ardhisparahita/cinema-booking-api/internal/service"
)

// Hanya FindBookingByUserID yang diimplementasikan; method lain akan panic kalau
// tanpa sengaja dipanggil (embedding interface yang nil).
type myBookingsRepo struct {
	repository.BookingRepository

	bookings []models.Booking
	total    int64
	err      error

	calls  int
	userID uint
	page   int
	limit  int
}

func (r *myBookingsRepo) FindBookingByUserID(_ context.Context, userID uint, page, limit int) ([]models.Booking, int64, error) {
	r.calls++
	r.userID = userID
	r.page = page
	r.limit = limit

	return r.bookings, r.total, r.err
}

func newMyBookingsService(repo *myBookingsRepo) service.BookingService {
	// GetMyBookings hanya memakai repository booking, dependency lain tidak dibutuhkan.
	return service.NewBookingService(repo, nil, nil, nil, nil, 0)
}

func TestGetMyBookings_PassesUserAndPaginationToRepository(t *testing.T) {
	repo := &myBookingsRepo{}

	if _, _, err := newMyBookingsService(repo).GetMyBookings(context.Background(), 7, 3, 20); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.calls != 1 || repo.userID != 7 || repo.page != 3 || repo.limit != 20 {
		t.Errorf("repo calls=%d userID=%d page=%d limit=%d, want 1 call with userID=7 page=3 limit=20",
			repo.calls, repo.userID, repo.page, repo.limit)
	}
}

func TestGetMyBookings_ReturnsMappedBookingsAndTotal(t *testing.T) {
	expiresAt := time.Now().Add(time.Hour)
	repo := &myBookingsRepo{
		bookings: []models.Booking{
			{ID: 12, BookingCode: "BK-AAA", UserID: 7, ShowtimeID: 2, TotalPrice: 70000, Status: "confirmed", ExpiresAt: &expiresAt},
			{ID: 11, BookingCode: "BK-BBB", UserID: 7, ShowtimeID: 2, TotalPrice: 35000, Status: "cancelled", ExpiresAt: &expiresAt},
		},
		total: 25,
	}

	res, total, err := newMyBookingsService(repo).GetMyBookings(context.Background(), 7, 1, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if total != 25 {
		t.Errorf("total = %d, want 25 (total of all bookings, not the page size)", total)
	}

	if len(res) != 2 || res[0].ID != 12 || res[1].ID != 11 {
		t.Fatalf("unexpected result order: %+v", res)
	}

	if res[0].BookingCode != "BK-AAA" || res[0].Status != "confirmed" || res[0].TotalPrice != 70000 {
		t.Errorf("unexpected mapping: %+v", res[0])
	}
}

func TestGetMyBookings_EmptyPageIsNotNil(t *testing.T) {
	repo := &myBookingsRepo{total: 3}

	res, total, err := newMyBookingsService(repo).GetMyBookings(context.Background(), 7, 5, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res == nil || len(res) != 0 {
		t.Errorf("result = %#v, want empty non-nil slice (JSON [])", res)
	}

	if total != 3 {
		t.Errorf("total = %d, want 3", total)
	}
}

func TestGetMyBookings_RepositoryError(t *testing.T) {
	dbErr := errors.New("db down")
	repo := &myBookingsRepo{err: dbErr, total: 99}

	res, total, err := newMyBookingsService(repo).GetMyBookings(context.Background(), 7, 1, 10)
	if !errors.Is(err, dbErr) {
		t.Fatalf("error = %v, want %v", err, dbErr)
	}

	if res != nil || total != 0 {
		t.Errorf("result = %#v total = %d, want nil and 0 on error", res, total)
	}
}
