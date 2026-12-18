package request

// ShowtimeFilterRequest adalah query string opsional untuk GET /showtimes.
// Date berformat YYYY-MM-DD dan dibaca dalam zona waktu server.
type ShowtimeFilterRequest struct {
	MovieID   uint   `query:"movie_id"`
	TheaterID uint   `query:"theater_id"`
	Date      string `query:"date"`
}
