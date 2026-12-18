package repository

import (
	"context"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/models"
	"gorm.io/gorm"
)

// SeatBookingStatus adalah status booking aktif untuk satu kursi di sebuah showtime.
// Status hanya "confirmed" atau "pending" (pending yang belum kedaluwarsa).
type SeatBookingStatus struct {
	SeatID uint
	Status string
}

type BookingRepository interface {
	CreateBooking(ctx context.Context, tx *gorm.DB, booking *models.Booking) error
	CreateBookingSeats(ctx context.Context, tx *gorm.DB, bookingSeats []models.BookingSeat) error
	FindBookingByID(ctx context.Context, id uint) (*models.Booking, error)
	FindBookingByUserID(ctx context.Context, userID uint, page, limit int) ([]models.Booking, int64, error)
	FindBookedSeatIDs(ctx context.Context, showtimeID uint, seatIDs []uint) ([]uint, error)
	FindSeatBookingStatuses(ctx context.Context, showtimeID uint) ([]SeatBookingStatus, error)
	CancelBooking(ctx context.Context, id uint) error
	DeleteBookingSeats(ctx context.Context, tx *gorm.DB, bookingID uint) error
	FindExpiredPendingBookings(ctx context.Context, now time.Time) ([]models.Booking, error)
	ExpireBooking(ctx context.Context, tx *gorm.DB, bookingID uint) error
	FindBookingByIDForUpdate(ctx context.Context, id uint) (*models.Booking, error)
	ConfirmBooking(ctx context.Context, id uint) error
}
