package test

import (
	"context"
	"testing"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/repository"
)

// Menguji query SQL FindAllShowtimes (filter movie, theater, tanggal) dengan DB sungguhan.
// Fixture membuat theater dan movie baru, jadi filter pada keduanya hanya cocok dengan
// satu showtime milik test ini.
func TestShowtimeListFilter(t *testing.T) {
	deps := SetupTestDependencies(t)
	data := createBookingTestData(t, deps.DB)
	repo := repository.NewShowtimeRepository(deps.DB)
	ctx := context.Background()

	startLocal := data.Showtime.StartTime.In(time.Local)
	dayFrom := time.Date(startLocal.Year(), startLocal.Month(), startLocal.Day(), 0, 0, 0, 0, time.Local)
	dayTo := dayFrom.AddDate(0, 0, 1)
	farFrom := dayFrom.AddDate(0, 0, 30)
	farTo := farFrom.AddDate(0, 0, 1)

	tests := []struct {
		name   string
		filter repository.ShowtimeFilter
		want   int
	}{
		{"by theater", repository.ShowtimeFilter{TheaterID: data.Theater.ID}, 1},
		{"by movie", repository.ShowtimeFilter{MovieID: data.Movie.ID}, 1},
		{"by theater and movie", repository.ShowtimeFilter{TheaterID: data.Theater.ID, MovieID: data.Movie.ID}, 1},
		{"theater and same day", repository.ShowtimeFilter{TheaterID: data.Theater.ID, From: &dayFrom, To: &dayTo}, 1},
		{"theater and another day", repository.ShowtimeFilter{TheaterID: data.Theater.ID, From: &farFrom, To: &farTo}, 0},
		{"unknown theater", repository.ShowtimeFilter{TheaterID: data.Theater.ID + 100000}, 0},
		{"right theater, unknown movie", repository.ShowtimeFilter{TheaterID: data.Theater.ID, MovieID: data.Movie.ID + 100000}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, total, err := repo.FindAllShowtimes(ctx, 1, 100, tt.filter)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != tt.want || int(total) != tt.want {
				t.Fatalf("got %d rows with total %d, want %d", len(got), total, tt.want)
			}

			if tt.want == 1 && got[0].ID != data.Showtime.ID {
				t.Errorf("showtime id = %d, want %d", got[0].ID, data.Showtime.ID)
			}
		})
	}

	t.Run("total ignores pagination", func(t *testing.T) {
		got, total, err := repo.FindAllShowtimes(ctx, 2, 1, repository.ShowtimeFilter{TheaterID: data.Theater.ID})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(got) != 0 || total != 1 {
			t.Errorf("page 2 returned %d rows with total %d, want 0 rows and total 1", len(got), total)
		}
	})
}
