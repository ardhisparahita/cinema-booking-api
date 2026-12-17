package test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/response"
	"github.com/ardhisparahita/cinema-booking-api/internal/models"
	"github.com/ardhisparahita/cinema-booking-api/internal/repository"
	"github.com/ardhisparahita/cinema-booking-api/internal/service"
)

func seatStatuses(res *response.ShowtimeSeatsResponse) map[uint]string {
	out := make(map[uint]string, len(res.Seats))
	for _, s := range res.Seats {
		out[s.SeatID] = s.Status
	}
	return out
}

// Menguji query SQL FindSeatBookingStatuses dan lock Redis (FindLockedSeatIDs)
// lewat service, dengan DB dan Redis sungguhan.
func TestSeatAvailability(t *testing.T) {
	deps := SetupTestDependencies(t)
	data := createBookingTestData(t, deps.DB)
	ctx := context.Background()

	svc := service.NewSeatAvailabilityService(
		repository.NewShowtimeRepository(deps.DB),
		repository.NewSeatRepository(deps.DB),
		deps.BookingRepo,
		deps.SeatLocker,
	)

	seat1 := data.Seats[0].ID
	seat2 := data.Seats[1].ID
	showtimeID := data.Showtime.ID

	assertStatuses := func(step string, want1, want2 string) {
		t.Helper()

		res, err := svc.GetShowtimeSeats(ctx, showtimeID)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", step, err)
		}

		got := seatStatuses(res)
		if got[seat1] != want1 || got[seat2] != want2 {
			t.Fatalf("%s: seat1=%q seat2=%q, want seat1=%q seat2=%q", step, got[seat1], got[seat2], want1, want2)
		}
	}

	assertStatuses("initial", response.SeatStatusAvailable, response.SeatStatusAvailable)

	locked, err := deps.SeatLocker.LockSeats(ctx, showtimeID, []uint{seat1}, "seat-availability-test", time.Minute)
	if err != nil || !locked {
		t.Fatalf("failed to lock seat 1: locked=%v err=%v", locked, err)
	}
	t.Cleanup(func() {
		_ = deps.SeatLocker.UnlockSeats(ctx, showtimeID, []uint{seat1}, "seat-availability-test")
	})

	assertStatuses("seat 1 locked in redis", response.SeatStatusLocked, response.SeatStatusAvailable)

	expiresAt := time.Now().Add(time.Hour)
	booking := models.Booking{
		BookingCode: fmt.Sprintf("SA%d", time.Now().UnixMilli()),
		UserID:      data.User.ID,
		ShowtimeID:  showtimeID,
		TotalPrice:  35000,
		Status:      "confirmed",
		ExpiresAt:   &expiresAt,
	}
	if err := deps.DB.Create(&booking).Error; err != nil {
		t.Fatalf("failed to create booking: %v", err)
	}

	bookingSeat := models.BookingSeat{
		BookingID:  booking.ID,
		ShowtimeID: showtimeID,
		SeatID:     seat2,
		Price:      35000,
	}
	if err := deps.DB.Create(&bookingSeat).Error; err != nil {
		t.Fatalf("failed to create booking seat: %v", err)
	}

	assertStatuses("seat 2 confirmed", response.SeatStatusLocked, response.SeatStatusBooked)

	if err := deps.DB.Model(&booking).Update("status", "pending").Error; err != nil {
		t.Fatalf("failed to set booking pending: %v", err)
	}

	assertStatuses("seat 2 pending (not expired)", response.SeatStatusLocked, response.SeatStatusLocked)

	if err := deps.DB.Model(&booking).Update("expires_at", time.Now().Add(-time.Minute)).Error; err != nil {
		t.Fatalf("failed to expire booking: %v", err)
	}

	assertStatuses("seat 2 pending but expired", response.SeatStatusLocked, response.SeatStatusAvailable)

	if err := deps.DB.Model(&booking).Update("status", "cancelled").Error; err != nil {
		t.Fatalf("failed to cancel booking: %v", err)
	}

	assertStatuses("seat 2 cancelled", response.SeatStatusLocked, response.SeatStatusAvailable)
}
