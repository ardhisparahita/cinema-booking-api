package handler

import (
	"errors"
	"strconv"

	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/service"
	"github.com/ardhisparahita/cinema-booking-api/pkg/utils"
	"github.com/gofiber/fiber/v3"
)

type ShowtimeSeatHandler struct {
	Service service.SeatAvailabilityService
}

func NewShowtimeSeatHandler(service service.SeatAvailabilityService) *ShowtimeSeatHandler {
	return &ShowtimeSeatHandler{
		Service: service,
	}
}

func (h *ShowtimeSeatHandler) GetSeats(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return utils.ResponseError(
			c,
			fiber.StatusBadRequest,
			"invalid showtime id",
			err,
		)
	}

	res, err := h.Service.GetShowtimeSeats(c.Context(), uint(id))
	if err != nil {
		if errors.Is(err, appErrors.ErrShowtimeNotFound) {
			return utils.ResponseError(
				c,
				fiber.StatusNotFound,
				"showtime not found",
				err,
			)
		}

		return utils.ResponseError(
			c,
			fiber.StatusInternalServerError,
			"failed to get showtime seats",
			err,
		)
	}

	return utils.ResponseSuccess(
		c,
		fiber.StatusOK,
		"showtime seats retrieved successfully",
		res,
	)
}
