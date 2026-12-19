package test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/models"
	"github.com/ardhisparahita/cinema-booking-api/internal/repository"
)

// Membuktikan aturan foreign key RESTRICT di MySQL sungguhan diterjemahkan menjadi
// ErrResourceInUse (bukan error mentah), dan bahwa data yang tidak dirujuk tetap bisa dihapus.
func TestDeleteConflictWhenStillReferenced(t *testing.T) {
	deps := SetupTestDependencies(t)
	data := createBookingTestData(t, deps.DB)
	ctx := context.Background()

	movieRepo := repository.NewMovieRepository(deps.DB)
	theaterRepo := repository.NewTheaterRepository(deps.DB)
	studioRepo := repository.NewStudioRepository(deps.DB)
	seatRepo := repository.NewSeatRepository(deps.DB)
	showtimeRepo := repository.NewShowtimeRepository(deps.DB)

	assertInUse := func(name string, err error) {
		t.Helper()

		if !errors.Is(err, appErrors.ErrResourceInUse) {
			t.Fatalf("%s: error = %v, want ErrResourceInUse", name, err)
		}
	}

	// Showtime merujuk movie dan studio (RESTRICT).
	assertInUse("delete movie that has a showtime", movieRepo.DeleteMovie(ctx, data.Movie.ID))
	assertInUse("delete studio that has a showtime", studioRepo.DeleteStudio(ctx, data.Studio.ID))

	// Theater -> studio dihapus berantai (CASCADE), tapi studio masih dirujuk showtime (RESTRICT).
	assertInUse("delete theater whose studio has a showtime", theaterRepo.DeleteTheater(ctx, data.Theater.ID))

	// Booking merujuk showtime, booking_seats merujuk seat (RESTRICT).
	expiresAt := time.Now().Add(time.Hour)
	booking := models.Booking{
		BookingCode: fmt.Sprintf("DC%d", time.Now().UnixMilli()),
		UserID:      data.User.ID,
		ShowtimeID:  data.Showtime.ID,
		TotalPrice:  35000,
		Status:      "confirmed",
		ExpiresAt:   &expiresAt,
	}
	if err := deps.DB.Create(&booking).Error; err != nil {
		t.Fatalf("failed to create booking: %v", err)
	}

	bookingSeat := models.BookingSeat{
		BookingID:  booking.ID,
		ShowtimeID: data.Showtime.ID,
		SeatID:     data.Seats[0].ID,
		Price:      35000,
	}
	if err := deps.DB.Create(&bookingSeat).Error; err != nil {
		t.Fatalf("failed to create booking seat: %v", err)
	}

	assertInUse("delete showtime that has a booking", showtimeRepo.DeleteShowtime(ctx, data.Showtime.ID))
	assertInUse("delete seat that is part of a booking", seatRepo.DeleteSeat(ctx, uint16(data.Seats[0].ID)))

	// Kontrol positif: setelah booking dihapus (booking_seats ikut terhapus berantai),
	// data yang tidak dirujuk lagi bisa dihapus tanpa error.
	if err := deps.DB.Delete(&booking).Error; err != nil {
		t.Fatalf("failed to delete booking: %v", err)
	}

	if err := seatRepo.DeleteSeat(ctx, uint16(data.Seats[0].ID)); err != nil {
		t.Errorf("delete seat without bookings: unexpected error: %v", err)
	}

	if err := showtimeRepo.DeleteShowtime(ctx, data.Showtime.ID); err != nil {
		t.Errorf("delete showtime without bookings: unexpected error: %v", err)
	}

	if err := movieRepo.DeleteMovie(ctx, data.Movie.ID); err != nil {
		t.Errorf("delete movie without showtimes: unexpected error: %v", err)
	}

	// Id yang tidak ada tetap "not found", bukan "in use".
	if err := movieRepo.DeleteMovie(ctx, data.Movie.ID+100000); !errors.Is(err, appErrors.ErrMovieNotFound) {
		t.Errorf("delete unknown movie: error = %v, want ErrMovieNotFound", err)
	}
}
