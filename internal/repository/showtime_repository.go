package repository

import (
	"context"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/internal/models"
)

// ShowtimeFilter membatasi hasil list showtime. Field yang kosong diabaikan.
// From inklusif, To eksklusif, keduanya dibandingkan dengan start_time.
type ShowtimeFilter struct {
	MovieID   uint
	TheaterID uint
	From      *time.Time
	To        *time.Time
}

type ShowtimeRepository interface {
	CreateShowtime(ctx context.Context, showtime *models.Showtime) error
	FindAllShowtimes(ctx context.Context, page, limit int, filter ShowtimeFilter) ([]models.Showtime, int64, error)
	FindShowtimeByID(ctx context.Context, id uint) (*models.Showtime, error)
	FindShowtimeByStudioAndTime(ctx context.Context, studioID uint, startTime time.Time, endTime time.Time, excludeID uint) ([]models.Showtime, error)
	UpdateShowtime(ctx context.Context, showtime *models.Showtime) error
	DeleteShowtime(ctx context.Context, id uint) error
}
