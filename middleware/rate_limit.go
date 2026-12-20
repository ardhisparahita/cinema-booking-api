package middleware

import (
	"errors"
	"time"

	"github.com/ardhisparahita/cinema-booking-api/pkg/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

// RateLimit membatasi jumlah request per IP dalam satu jendela waktu. Satu instance
// bisa dipakai di beberapa path: penghitungnya dipisah per IP dan per path.
//
// Penghitung disimpan di memori proses, jadi batasnya berlaku per instance aplikasi.
// Di belakang reverse proxy, c.IP() hanya benar kalau Fiber dikonfigurasi untuk
// mempercayai proxy tersebut.
func RateLimit(max int, window time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: window,
		KeyGenerator: func(c fiber.Ctx) string {
			return c.IP() + "|" + c.Path()
		},
		LimitReached: func(c fiber.Ctx) error {
			return utils.ResponseError(
				c,
				fiber.StatusTooManyRequests,
				"too many requests, please try again later",
				errors.New("rate limit exceeded"),
			)
		},
	})
}
