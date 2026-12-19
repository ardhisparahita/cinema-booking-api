package service

import (
	"context"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/request"
	"github.com/ardhisparahita/cinema-booking-api/internal/dto/response"
)

const (
	// BookingCutoff adalah batas penutupan booking sebelum film mulai.
	BookingCutoff = 15 * time.Minute

	// MaxSeatsPerBooking adalah jumlah kursi maksimum dalam satu booking.
	MaxSeatsPerBooking = 10
)

type BookingService interface {
	CreateBooking(ctx context.Context, userID uint, req request.CreateBookingRequest) (*response.BookingResponse, error)
	GetBookingByID(ctx context.Context, userID uint, id uint) (*response.BookingResponse, error)
	GetMyBookings(ctx context.Context, userID uint, page, limit int) ([]response.BookingResponse, int64, error)
	CancelBooking(ctx context.Context, userID uint, id uint) error
	ExpireBooking(ctx context.Context) error
}
