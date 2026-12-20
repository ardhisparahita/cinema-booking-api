package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

// CORS mengizinkan browser dari origin tertentu memanggil API.
//
// Daftar origin kosong berarti semua request lintas-origin ditolak browser. Ini sengaja
// ditangani di sini karena middleware cors bawaan Fiber memakai "*" kalau AllowOrigins kosong.
// Token dikirim lewat header Authorization (bukan cookie), jadi AllowCredentials tetap false.
func CORS(origins []string) fiber.Handler {
	if len(origins) == 0 {
		return func(c fiber.Ctx) error {
			return c.Next()
		}
	}

	return cors.New(cors.Config{
		AllowOrigins: origins,
		AllowMethods: []string{
			fiber.MethodGet,
			fiber.MethodPost,
			fiber.MethodPut,
			fiber.MethodDelete,
			fiber.MethodOptions,
		},
		AllowHeaders:  []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		ExposeHeaders: []string{"X-Request-ID", "X-Trace-Id", "Retry-After"},
		MaxAge:        600,
	})
}
