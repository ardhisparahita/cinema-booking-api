package response

const (
	SeatStatusAvailable = "available"
	SeatStatusLocked    = "locked"
	SeatStatusBooked    = "booked"
)

type SeatAvailabilityResponse struct {
	SeatID    uint   `json:"seat_id"`
	RowLabel  string `json:"row_label"`
	ColNumber uint16 `json:"col_number"`
	SeatType  string `json:"seat_type"`
	Status    string `json:"status"`
}

type SeatAvailabilitySummary struct {
	Total     int `json:"total"`
	Available int `json:"available"`
	Locked    int `json:"locked"`
	Booked    int `json:"booked"`
}

type ShowtimeSeatsResponse struct {
	ShowtimeID uint                       `json:"showtime_id"`
	StudioID   uint                       `json:"studio_id"`
	Price      float64                    `json:"price"`
	Summary    SeatAvailabilitySummary    `json:"summary"`
	Seats      []SeatAvailabilityResponse `json:"seats"`
}
