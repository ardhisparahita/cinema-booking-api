package handler

import (
	"github.com/gofiber/fiber/v3"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type HealthHandler struct {
	DB    *gorm.DB
	Redis *goredis.Client
}

func NewHealthHandler(db *gorm.DB, redis *goredis.Client) *HealthHandler {
	return &HealthHandler{
		DB:    db,
		Redis: redis,
	}
}

func (h *HealthHandler) Liveness(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "ok",
		"service": "cinema-booking-api",
	})
}

func (h *HealthHandler) Readiness(c fiber.Ctx) error {
	var dbErr error

	sqlDB, err := h.DB.DB()
	if err != nil {
		dbErr = err
	} else {
		dbErr = sqlDB.PingContext(c.Context())
	}

	redisErr := h.Redis.Ping(c.Context()).Err()

	code, report := buildReadiness(dbErr, redisErr)

	return c.Status(code).JSON(report)
}
