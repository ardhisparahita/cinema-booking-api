package service

import (
	"context"
	"errors"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/response"
	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/repository"
)

type SeatAvailabilityServiceImpl struct {
	showtimeRepo repository.ShowtimeRepository
	seatRepo     repository.SeatRepository
	bookingRepo  repository.BookingRepository
	locker       SeatLockReader
}

func NewSeatAvailabilityService(
	showtimeRepo repository.ShowtimeRepository,
	seatRepo repository.SeatRepository,
	bookingRepo repository.BookingRepository,
	locker SeatLockReader,
) SeatAvailabilityService {
	return &SeatAvailabilityServiceImpl{
		showtimeRepo: showtimeRepo,
		seatRepo:     seatRepo,
		bookingRepo:  bookingRepo,
		locker:       locker,
	}
}

// GetShowtimeSeats menghitung status tiap kursi di studio showtime:
//   - booked    : ada booking confirmed
//   - locked    : ada booking pending yang belum kedaluwarsa, atau lock aktif di Redis
//   - available : selain itu
//
// Booked selalu menang atas locked.
func (s *SeatAvailabilityServiceImpl) GetShowtimeSeats(ctx context.Context, showtimeID uint) (*response.ShowtimeSeatsResponse, error) {
	showtime, err := s.showtimeRepo.FindShowtimeByID(ctx, showtimeID)
	if err != nil {
		if errors.Is(err, appErrors.ErrShowtimeNotFound) {
			return nil, appErrors.ErrShowtimeNotFound
		}
		return nil, err
	}

	seats, err := s.seatRepo.FindAllSeats(ctx, showtime.StudioID)
	if err != nil {
		return nil, err
	}

	seatIDs := make([]uint, 0, len(seats))
	for _, seat := range seats {
		seatIDs = append(seatIDs, seat.ID)
	}

	bookings, err := s.bookingRepo.FindSeatBookingStatuses(ctx, showtimeID)
	if err != nil {
		return nil, err
	}

	lockedIDs, err := s.locker.FindLockedSeatIDs(ctx, showtimeID, seatIDs)
	if err != nil {
		return nil, err
	}

	booked := make(map[uint]bool)
	held := make(map[uint]bool)

	for _, b := range bookings {
		switch b.Status {
		case "confirmed":
			booked[b.SeatID] = true
		case "pending":
			held[b.SeatID] = true
		}
	}

	for _, id := range lockedIDs {
		held[id] = true
	}

	result := &response.ShowtimeSeatsResponse{
		ShowtimeID: showtime.ID,
		StudioID:   showtime.StudioID,
		Price:      showtime.Price,
		Seats:      make([]response.SeatAvailabilityResponse, 0, len(seats)),
	}

	for _, seat := range seats {
		status := response.SeatStatusAvailable

		switch {
		case booked[seat.ID]:
			status = response.SeatStatusBooked
			result.Summary.Booked++
		case held[seat.ID]:
			status = response.SeatStatusLocked
			result.Summary.Locked++
		default:
			result.Summary.Available++
		}

		result.Seats = append(result.Seats, response.SeatAvailabilityResponse{
			SeatID:    seat.ID,
			RowLabel:  seat.RowLabel,
			ColNumber: seat.ColNumber,
			SeatType:  seat.SeatType,
			Status:    status,
		})
	}

	result.Summary.Total = len(seats)

	return result, nil
}
