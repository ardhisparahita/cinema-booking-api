package service

import (
	"context"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/response"
)

// SeatLockReader dipenuhi oleh redis.SeatLocker. Dibuat sempit supaya service ini
// mudah dites tanpa Redis.
type SeatLockReader interface {
	FindLockedSeatIDs(ctx context.Context, showtimeID uint, seatIDs []uint) ([]uint, error)
}

type SeatAvailabilityService interface {
	GetShowtimeSeats(ctx context.Context, showtimeID uint) (*response.ShowtimeSeatsResponse, error)
}
