package handler

import (
	"errors"
	"strconv"

	"github.com/ardhisparahita/cinema-booking-api/internal/dto/request"
	"github.com/ardhisparahita/cinema-booking-api/internal/dto/response"
	appErrors "github.com/ardhisparahita/cinema-booking-api/internal/errors"
	"github.com/ardhisparahita/cinema-booking-api/internal/service"
	"github.com/ardhisparahita/cinema-booking-api/pkg/utils"
	"github.com/gofiber/fiber/v3"
)

type ShowtimeHandler struct {
	Service service.ShowtimeService
}

func NewShowtimeHandler(service service.ShowtimeService) *ShowtimeHandler {
	return &ShowtimeHandler{
		Service: service,
	}
}

func (h *ShowtimeHandler) GetAll(c fiber.Ctx) error {
	var query request.PaginationRequest

	if err := c.Bind().Query(&query); err != nil {
		return utils.ResponseError(
			c,
			fiber.StatusBadRequest,
			"invalid pagination parameter",
			err,
		)
	}

	var filter request.ShowtimeFilterRequest

	if err := c.Bind().Query(&filter); err != nil {
		return utils.ResponseError(
			c,
			fiber.StatusBadRequest,
			"invalid filter parameter",
			err,
		)
	}

	pagination := utils.GetPagination(query.Page, query.Limit)

	res, total, err := h.Service.GetAllShowtimes(c.Context(), pagination.Page, pagination.Limit, filter)
	if err != nil {
		if errors.Is(err, appErrors.ErrInvalidShowtimeFilterDate) {
			return utils.ResponseError(
				c,
				fiber.StatusBadRequest,
				err.Error(),
				err,
			)
		}

		return utils.ResponseError(
			c,
			fiber.StatusInternalServerError,
			"failed to get showtimes",
			err,
		)
	}

	data := struct {
		Data       []response.ShowtimeResponse
		Pagination response.PaginationResponse
	}{
		Data: res,
		Pagination: response.PaginationResponse{
			Page:       pagination.Page,
			Limit:      pagination.Limit,
			Total:      total,
			TotalPages: utils.GetTotalPage(total, pagination.Limit),
		},
	}

	return utils.ResponseSuccess(
		c,
		fiber.StatusOK,
		"showtimes retrieved successfully",
		data,
	)
}

func (h *ShowtimeHandler) GetByID(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return utils.ResponseError(
			c,
			fiber.StatusBadRequest,
			"invalid showtime id",
			err,
		)
	}

	res, err := h.Service.GetShowtimeByID(c.Context(), uint(id))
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
			"failed to get showtime",
			err,
		)
	}

	return utils.ResponseSuccess(
		c,
		fiber.StatusOK,
		"showtime retrieved successfully",
		res,
	)
}

func (h *ShowtimeHandler) Create(c fiber.Ctx) error {
	var req request.CreateAndUpdateShowtimeRequest

	if err := c.Bind().Body(&req); err != nil {
		return utils.ResponseError(
			c,
			fiber.StatusBadRequest,
			"invalid request body",
			err,
		)
	}

	if err := utils.ValidationStruct(req); err != nil {
		return utils.ResponseError(
			c,
			fiber.StatusBadRequest,
			"validation failed",
			err,
		)
	}

	res, err := h.Service.CreateShowtime(c.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, appErrors.ErrMovieNotFound):
			return utils.ResponseError(
				c,
				fiber.StatusNotFound,
				"movie not found",
				err,
			)
		case errors.Is(err, appErrors.ErrStudioNotFound):
			return utils.ResponseError(
				c,
				fiber.StatusNotFound,
				"studio not found",
				err,
			)
		case errors.Is(err, appErrors.ErrInvalidShowtimeTime), errors.Is(err, appErrors.ErrInvalidShowtimePrice):
			return utils.ResponseError(
				c,
				fiber.StatusNotFound,
				"invalid showtime data",
				err,
			)
		case errors.Is(err, appErrors.ErrShowtimeConflict):
			return utils.ResponseError(
				c,
				fiber.StatusConflict,
				"showtime conflicts with another showtime",
				err,
			)
		case errors.Is(err, appErrors.ErrInvalidShowtimeInPast):
			return utils.ResponseError(
				c,
				fiber.StatusBadRequest,
				"showtime cannot be in the past",
				err,
			)
		default:
			return utils.ResponseError(
				c,
				fiber.StatusInternalServerError,
				"failed to create showtime",
				err,
			)
		}
	}

	return utils.ResponseSuccess(
		c,
		fiber.StatusCreated,
		"showtime created successfully",
		res,
	)
}

func (h *ShowtimeHandler) Update(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return utils.ResponseError(
			c,
			fiber.StatusBadRequest,
			"invalid showtime id",
			err,
		)
	}

	var req request.CreateAndUpdateShowtimeRequest

	if err := c.Bind().Body(&req); err != nil {
		return utils.ResponseError(
			c,
			fiber.StatusBadRequest,
			"invalid request body",
			err,
		)
	}

	if err := utils.ValidationStruct(req); err != nil {
		return utils.ResponseError(
			c,
			fiber.StatusBadRequest,
			"validation failed",
			err,
		)
	}

	res, err := h.Service.UpdateShowtime(c.Context(), uint(id), req)
	if err != nil {
		switch {
		case errors.Is(err, appErrors.ErrShowtimeNotFound):
			return utils.ResponseError(
				c,
				fiber.StatusNotFound,
				"showtime not found",
				err,
			)
		case errors.Is(err, appErrors.ErrMovieNotFound):
			return utils.ResponseError(
				c,
				fiber.StatusNotFound,
				"movie not found",
				err,
			)
		case errors.Is(err, appErrors.ErrStudioNotFound):
			return utils.ResponseError(
				c,
				fiber.StatusNotFound,
				"studio not found",
				err,
			)
		case errors.Is(err, appErrors.ErrInvalidShowtimeTime), errors.Is(err, appErrors.ErrInvalidShowtimePrice):
			return utils.ResponseError(
				c,
				fiber.StatusBadRequest,
				"invalid showtime data",
				err,
			)
		case errors.Is(err, appErrors.ErrShowtimeConflict):
			return utils.ResponseError(
				c,
				fiber.StatusConflict,
				"showtime conflicts with another showtime",
				err,
			)
		case errors.Is(err, appErrors.ErrInvalidShowtimeInPast):
			return utils.ResponseError(
				c,
				fiber.StatusBadRequest,
				"showtime cannot be in the past",
				err,
			)
		default:
			return utils.ResponseError(
				c,
				fiber.StatusInternalServerError,
				"failed to update showtime",
				err,
			)
		}
	}

	return utils.ResponseSuccess(
		c,
		fiber.StatusOK,
		"showtime updated successfully",
		res,
	)
}

func (h *ShowtimeHandler) Delete(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return utils.ResponseError(
			c,
			fiber.StatusBadRequest,
			"invalid showtime id",
			err,
		)
	}

	if err := h.Service.DeleteShowtime(c.Context(), uint(id)); err != nil {
		if errors.Is(err, appErrors.ErrShowtimeNotFound) {
			return utils.ResponseError(
				c,
				fiber.StatusNotFound,
				"showtime not found",
				err,
			)
		}
		if errors.Is(err, appErrors.ErrResourceInUse) {
			return utils.ResponseError(
				c,
				fiber.StatusConflict,
				"showtime cannot be deleted because it already has bookings",
				err,
			)
		}

		return utils.ResponseError(
			c,
			fiber.StatusInternalServerError,
			"failed to delete showtime",
			err,
		)
	}

	return utils.ResponseSuccess(
		c,
		fiber.StatusOK,
		"showtime deleted successfully",
		nil,
	)
}
