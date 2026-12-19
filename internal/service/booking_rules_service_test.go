package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/request"
	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/models"
	"github.com/ardhisparahita/cinema-booking-api/internal/repository"
	"github.com/ardhisparahita/cinema-booking-api/internal/service"
)

// Test ini hanya menyentuh aturan yang dicek sebelum kursi dikunci dan sebelum
// transaksi database, jadi cukup dengan stub tipis (embedding interface yang nil).

type rulesShowtimeRepo struct {
	repository.ShowtimeRepository

	showtime *models.Showtime
	calls    int
}

func (r *rulesShowtimeRepo) FindShowtimeByID(_ context.Context, _ uint) (*models.Showtime, error) {
	r.calls++
	return r.showtime, nil
}

// rulesSeatRepo selalu mengembalikan daftar kosong. Akibatnya CreateBooking yang
// lolos semua aturan sebelumnya berhenti dengan ErrSeatNotFound; itu dipakai sebagai
// penanda bahwa aturan waktu dan jumlah kursi sudah dilewati.
type rulesSeatRepo struct {
	repository.SeatRepository

	calls int
}

func (r *rulesSeatRepo) FindSeatByIDs(_ context.Context, _ []uint) ([]models.Seat, error) {
	r.calls++
	return nil, nil
}

func newRulesService(showtime *models.Showtime) (service.BookingService, *rulesShowtimeRepo, *rulesSeatRepo) {
	showtimeRepo := &rulesShowtimeRepo{showtime: showtime}
	seatRepo := &rulesSeatRepo{}

	return service.NewBookingService(nil, showtimeRepo, seatRepo, nil, nil, 0), showtimeRepo, seatRepo
}

func seatIDs(n int) []uint {
	ids := make([]uint, 0, n)
	for i := 1; i <= n; i++ {
		ids = append(ids, uint(i))
	}
	return ids
}

func showtimeStartingIn(d time.Duration) *models.Showtime {
	start := time.Now().Add(d)

	return &models.Showtime{ID: 1, StudioID: 1, Price: 35000, StartTime: start, EndTime: start.Add(2 * time.Hour)}
}

func TestCreateBooking_ConstantsMatchTheAgreedRules(t *testing.T) {
	if service.BookingCutoff != 15*time.Minute {
		t.Errorf("BookingCutoff = %v, want 15m", service.BookingCutoff)
	}

	if service.MaxSeatsPerBooking != 10 {
		t.Errorf("MaxSeatsPerBooking = %d, want 10", service.MaxSeatsPerBooking)
	}
}

func TestCreateBooking_Cutoff(t *testing.T) {
	tests := []struct {
		name     string
		showtime *models.Showtime
		wantErr  error
	}{
		{"starts in 1 hour is open", showtimeStartingIn(time.Hour), appErrors.ErrSeatNotFound},
		{"starts in 16 minutes is still open", showtimeStartingIn(16 * time.Minute), appErrors.ErrSeatNotFound},
		{"starts in 14 minutes is closed", showtimeStartingIn(14 * time.Minute), appErrors.ErrBookingClosed},
		{"starts in 1 minute is closed", showtimeStartingIn(time.Minute), appErrors.ErrBookingClosed},
		// Celah lama: film sudah mulai tapi belum selesai.
		{"already started but not finished is closed", showtimeStartingIn(-30 * time.Minute), appErrors.ErrBookingClosed},
		{"already finished", showtimeStartingIn(-3 * time.Hour), appErrors.ErrShowtimeFinished},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _, seatRepo := newRulesService(tt.showtime)

			_, err := svc.CreateBooking(context.Background(), 7, request.CreateBookingRequest{
				ShowtimeID: 1,
				SeatIDs:    []uint{1, 2},
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			reachedSeatLookup := seatRepo.calls > 0
			if reachedSeatLookup != errors.Is(tt.wantErr, appErrors.ErrSeatNotFound) {
				t.Errorf("seat lookup happened = %v, which does not match the expected outcome", reachedSeatLookup)
			}
		})
	}
}

func TestCreateBooking_MaxSeats(t *testing.T) {
	t.Run("exactly the maximum is accepted", func(t *testing.T) {
		svc, _, seatRepo := newRulesService(showtimeStartingIn(time.Hour))

		_, err := svc.CreateBooking(context.Background(), 7, request.CreateBookingRequest{
			ShowtimeID: 1,
			SeatIDs:    seatIDs(service.MaxSeatsPerBooking),
		})
		if !errors.Is(err, appErrors.ErrSeatNotFound) {
			t.Fatalf("error = %v, want the request to pass the seat count rule (ErrSeatNotFound from the stub)", err)
		}

		if seatRepo.calls != 1 {
			t.Errorf("seat lookup calls = %d, want 1", seatRepo.calls)
		}
	})

	t.Run("one more than the maximum is rejected", func(t *testing.T) {
		svc, showtimeRepo, seatRepo := newRulesService(showtimeStartingIn(time.Hour))

		_, err := svc.CreateBooking(context.Background(), 7, request.CreateBookingRequest{
			ShowtimeID: 1,
			SeatIDs:    seatIDs(service.MaxSeatsPerBooking + 1),
		})
		if !errors.Is(err, appErrors.ErrTooManySeats) {
			t.Fatalf("error = %v, want ErrTooManySeats", err)
		}

		if showtimeRepo.calls != 0 || seatRepo.calls != 0 {
			t.Errorf("repositories must not be queried: showtime=%d seats=%d", showtimeRepo.calls, seatRepo.calls)
		}
	})

	t.Run("empty seat list is still rejected", func(t *testing.T) {
		svc, _, _ := newRulesService(showtimeStartingIn(time.Hour))

		_, err := svc.CreateBooking(context.Background(), 7, request.CreateBookingRequest{ShowtimeID: 1})
		if !errors.Is(err, appErrors.ErrInvalidBookingSeats) {
			t.Fatalf("error = %v, want ErrInvalidBookingSeats", err)
		}
	})
}
