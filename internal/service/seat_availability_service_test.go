package service_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/response"
	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/models"
	"github.com/ardhisparahita/cinema-booking-api/internal/repository"
	"github.com/ardhisparahita/cinema-booking-api/internal/service"
)

// Stub memakai embedding interface: hanya method yang dipakai service ini yang
// diimplementasikan, method lain akan panic kalau tanpa sengaja terpanggil.

type seatAvailShowtimeRepo struct {
	repository.ShowtimeRepository
	showtime *models.Showtime
	err      error
}

func (r *seatAvailShowtimeRepo) FindShowtimeByID(_ context.Context, _ uint) (*models.Showtime, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.showtime, nil
}

type seatAvailSeatRepo struct {
	repository.SeatRepository
	seats    []models.Seat
	err      error
	called   bool
	studioID uint
}

func (r *seatAvailSeatRepo) FindAllSeats(_ context.Context, studioID uint) ([]models.Seat, error) {
	r.called = true
	r.studioID = studioID
	return r.seats, r.err
}

type seatAvailBookingRepo struct {
	repository.BookingRepository
	statuses   []repository.SeatBookingStatus
	err        error
	showtimeID uint
}

func (r *seatAvailBookingRepo) FindSeatBookingStatuses(_ context.Context, showtimeID uint) ([]repository.SeatBookingStatus, error) {
	r.showtimeID = showtimeID
	return r.statuses, r.err
}

type seatAvailLocker struct {
	locked     []uint
	err        error
	showtimeID uint
	seatIDs    []uint
}

func (l *seatAvailLocker) FindLockedSeatIDs(_ context.Context, showtimeID uint, seatIDs []uint) ([]uint, error) {
	l.showtimeID = showtimeID
	l.seatIDs = seatIDs
	return l.locked, l.err
}

type seatAvailFixture struct {
	showtimeRepo *seatAvailShowtimeRepo
	seatRepo     *seatAvailSeatRepo
	bookingRepo  *seatAvailBookingRepo
	locker       *seatAvailLocker
}

func newSeatAvailFixture() *seatAvailFixture {
	return &seatAvailFixture{
		showtimeRepo: &seatAvailShowtimeRepo{
			showtime: &models.Showtime{ID: 10, StudioID: 3, Price: 45000},
		},
		seatRepo: &seatAvailSeatRepo{
			seats: []models.Seat{
				{ID: 1, StudioID: 3, RowLabel: "A", ColNumber: 1, SeatType: "regular"},
				{ID: 2, StudioID: 3, RowLabel: "A", ColNumber: 2, SeatType: "regular"},
				{ID: 3, StudioID: 3, RowLabel: "A", ColNumber: 3, SeatType: "vip"},
				{ID: 4, StudioID: 3, RowLabel: "A", ColNumber: 4, SeatType: "vip"},
			},
		},
		bookingRepo: &seatAvailBookingRepo{},
		locker:      &seatAvailLocker{},
	}
}

func (f *seatAvailFixture) service() service.SeatAvailabilityService {
	return service.NewSeatAvailabilityService(f.showtimeRepo, f.seatRepo, f.bookingRepo, f.locker)
}

func statusBySeatID(res *response.ShowtimeSeatsResponse) map[uint]string {
	out := make(map[uint]string, len(res.Seats))
	for _, s := range res.Seats {
		out[s.SeatID] = s.Status
	}
	return out
}

func TestGetShowtimeSeats_MixedStatuses(t *testing.T) {
	f := newSeatAvailFixture()
	f.bookingRepo.statuses = []repository.SeatBookingStatus{
		{SeatID: 1, Status: "confirmed"},
		{SeatID: 2, Status: "pending"},
	}
	f.locker.locked = []uint{3}

	res, err := f.service().GetShowtimeSeats(context.Background(), 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := map[uint]string{
		1: response.SeatStatusBooked,
		2: response.SeatStatusLocked,
		3: response.SeatStatusLocked,
		4: response.SeatStatusAvailable,
	}
	if got := statusBySeatID(res); !reflect.DeepEqual(got, want) {
		t.Errorf("statuses = %v, want %v", got, want)
	}

	wantSummary := response.SeatAvailabilitySummary{Total: 4, Available: 1, Locked: 2, Booked: 1}
	if res.Summary != wantSummary {
		t.Errorf("summary = %+v, want %+v", res.Summary, wantSummary)
	}

	if res.ShowtimeID != 10 || res.StudioID != 3 || res.Price != 45000 {
		t.Errorf("unexpected header fields: %+v", res)
	}
}

func TestGetShowtimeSeats_KeepsSeatOrderAndFields(t *testing.T) {
	f := newSeatAvailFixture()

	res, err := f.service().GetShowtimeSeats(context.Background(), 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(res.Seats) != 4 {
		t.Fatalf("seats = %d, want 4", len(res.Seats))
	}

	for i, s := range res.Seats {
		if s.SeatID != uint(i+1) {
			t.Errorf("seats[%d].SeatID = %d, want %d", i, s.SeatID, i+1)
		}
	}

	third := res.Seats[2]
	if third.RowLabel != "A" || third.ColNumber != 3 || third.SeatType != "vip" {
		t.Errorf("unexpected seat fields: %+v", third)
	}
}

func TestGetShowtimeSeats_BookedWinsOverLocked(t *testing.T) {
	f := newSeatAvailFixture()
	f.bookingRepo.statuses = []repository.SeatBookingStatus{{SeatID: 1, Status: "confirmed"}}
	f.locker.locked = []uint{1}

	res, err := f.service().GetShowtimeSeats(context.Background(), 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := statusBySeatID(res)[1]; got != response.SeatStatusBooked {
		t.Errorf("seat 1 = %q, want booked", got)
	}

	if res.Summary.Booked != 1 || res.Summary.Locked != 0 {
		t.Errorf("summary = %+v, seat must be counted once as booked", res.Summary)
	}
}

func TestGetShowtimeSeats_AllAvailable(t *testing.T) {
	f := newSeatAvailFixture()

	res, err := f.service().GetShowtimeSeats(context.Background(), 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := response.SeatAvailabilitySummary{Total: 4, Available: 4}
	if res.Summary != want {
		t.Errorf("summary = %+v, want %+v", res.Summary, want)
	}
}

func TestGetShowtimeSeats_StudioWithoutSeats(t *testing.T) {
	f := newSeatAvailFixture()
	f.seatRepo.seats = nil

	res, err := f.service().GetShowtimeSeats(context.Background(), 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if res.Seats == nil || len(res.Seats) != 0 {
		t.Errorf("Seats = %#v, want empty non-nil slice (JSON [])", res.Seats)
	}

	if res.Summary != (response.SeatAvailabilitySummary{}) {
		t.Errorf("summary = %+v, want zero", res.Summary)
	}
}

func TestGetShowtimeSeats_QueriesTheRightScope(t *testing.T) {
	f := newSeatAvailFixture()

	if _, err := f.service().GetShowtimeSeats(context.Background(), 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if f.seatRepo.studioID != 3 {
		t.Errorf("seats loaded for studio %d, want the showtime's studio 3", f.seatRepo.studioID)
	}
	if f.bookingRepo.showtimeID != 10 {
		t.Errorf("booking statuses loaded for showtime %d, want 10", f.bookingRepo.showtimeID)
	}
	if f.locker.showtimeID != 10 {
		t.Errorf("locks loaded for showtime %d, want 10", f.locker.showtimeID)
	}
	if !reflect.DeepEqual(f.locker.seatIDs, []uint{1, 2, 3, 4}) {
		t.Errorf("locks checked for seats %v, want all studio seats", f.locker.seatIDs)
	}
}

func TestGetShowtimeSeats_ShowtimeNotFound(t *testing.T) {
	f := newSeatAvailFixture()
	f.showtimeRepo.err = appErrors.ErrShowtimeNotFound

	_, err := f.service().GetShowtimeSeats(context.Background(), 99)
	if !errors.Is(err, appErrors.ErrShowtimeNotFound) {
		t.Fatalf("error = %v, want ErrShowtimeNotFound", err)
	}

	if f.seatRepo.called {
		t.Errorf("seats must not be loaded when the showtime does not exist")
	}
}

func TestGetShowtimeSeats_PassesThroughDependencyErrors(t *testing.T) {
	dbErr := errors.New("db down")

	tests := []struct {
		name   string
		break_ func(f *seatAvailFixture)
	}{
		{"showtime repo", func(f *seatAvailFixture) { f.showtimeRepo.err = dbErr }},
		{"seat repo", func(f *seatAvailFixture) { f.seatRepo.err = dbErr }},
		{"booking repo", func(f *seatAvailFixture) { f.bookingRepo.err = dbErr }},
		{"redis locker", func(f *seatAvailFixture) { f.locker.err = dbErr }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newSeatAvailFixture()
			tt.break_(f)

			res, err := f.service().GetShowtimeSeats(context.Background(), 10)
			if !errors.Is(err, dbErr) {
				t.Fatalf("error = %v, want %v", err, dbErr)
			}
			if res != nil {
				t.Errorf("response must be nil on error, got %+v", res)
			}
		})
	}
}
