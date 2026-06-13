package handler

import (
	"errors"
	"reflect"
	"strconv"
	"strings"

	"github.com/example/user-age-api/internal/models"
	"github.com/example/user-age-api/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

const (
	defaultPage   = 1
	defaultLimit  = 20
	maxLimit      = 100
	maxPageOffset = int64(1<<31 - 1)
)

type UserHandler struct {
	service   *service.UserService
	validator *validator.Validate
	logger    *zap.Logger
}

func NewUserHandler(userService *service.UserService, logger *zap.Logger) *UserHandler {
	validate := validator.New()
	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	return &UserHandler{
		service:   userService,
		validator: validate,
		logger:    logger,
	}
}

func (h *UserHandler) Create(c *fiber.Ctx) error {
	var request models.UserRequest
	if err := c.BodyParser(&request); err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_json", "request body must be valid JSON", nil)
	}
	if details := h.validationErrors(request); details != nil {
		return writeError(c, fiber.StatusBadRequest, "validation_error", "request validation failed", details)
	}

	user, err := h.service.Create(c.UserContext(), request.Name, request.DOB)
	if err != nil {
		return h.handleServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(models.NewUserResponse(user))
}

func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_id", err.Error(), nil)
	}

	user, err := h.service.GetByID(c.UserContext(), id)
	if err != nil {
		return h.handleServiceError(c, err)
	}
	return c.JSON(models.NewUserWithAgeResponse(user))
}

func (h *UserHandler) List(c *fiber.Ctx) error {
	page, limit, err := parsePagination(c)
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_pagination", err.Error(), nil)
	}

	offset := int32((page - 1) * limit)
	users, err := h.service.List(c.UserContext(), int32(limit), offset)
	if err != nil {
		return h.handleServiceError(c, err)
	}

	response := make([]models.UserWithAgeResponse, 0, len(users))
	for _, user := range users {
		response = append(response, models.NewUserWithAgeResponse(user))
	}

	c.Set("X-Page", strconv.Itoa(page))
	c.Set("X-Limit", strconv.Itoa(limit))
	return c.JSON(response)
}

func (h *UserHandler) Update(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_id", err.Error(), nil)
	}

	var request models.UserRequest
	if err := c.BodyParser(&request); err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_json", "request body must be valid JSON", nil)
	}
	if details := h.validationErrors(request); details != nil {
		return writeError(c, fiber.StatusBadRequest, "validation_error", "request validation failed", details)
	}

	user, err := h.service.Update(c.UserContext(), id, request.Name, request.DOB)
	if err != nil {
		return h.handleServiceError(c, err)
	}
	return c.JSON(models.NewUserResponse(user))
}

func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return writeError(c, fiber.StatusBadRequest, "invalid_id", err.Error(), nil)
	}

	if err := h.service.Delete(c.UserContext(), id); err != nil {
		return h.handleServiceError(c, err)
	}
	return c.Status(fiber.StatusNoContent).Send(nil)
}

func (h *UserHandler) validationErrors(request models.UserRequest) map[string]string {
	err := h.validator.Struct(request)
	if err == nil {
		return nil
	}

	details := make(map[string]string)
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		details["request"] = "request validation failed"
		return details
	}

	for _, fieldError := range validationErrors {
		switch fieldError.Tag() {
		case "required":
			details[fieldError.Field()] = "is required"
		case "min":
			details[fieldError.Field()] = "must be at least " + fieldError.Param() + " characters"
		case "max":
			details[fieldError.Field()] = "must be at most " + fieldError.Param() + " characters"
		case "datetime":
			details[fieldError.Field()] = "must use YYYY-MM-DD format"
		default:
			details[fieldError.Field()] = "is invalid"
		}
	}
	return details
}

func (h *UserHandler) handleServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrUserNotFound):
		return writeError(c, fiber.StatusNotFound, "user_not_found", "user not found", nil)
	case errors.Is(err, service.ErrInvalidName):
		return writeError(c, fiber.StatusBadRequest, "validation_error", err.Error(), nil)
	case errors.Is(err, service.ErrInvalidDOB):
		return writeError(c, fiber.StatusBadRequest, "validation_error", err.Error(), nil)
	default:
		h.logger.Error("request failed", zap.Error(err))
		return writeError(c, fiber.StatusInternalServerError, "internal_error", "internal server error", nil)
	}
}

func parseID(value string) (int32, error) {
	id, err := strconv.ParseInt(value, 10, 32)
	if err != nil || id <= 0 {
		return 0, errors.New("id must be a positive integer")
	}
	return int32(id), nil
}

func parsePagination(c *fiber.Ctx) (int, int, error) {
	page, err := positiveQueryInt(c.Query("page"), defaultPage)
	if err != nil {
		return 0, 0, errors.New("page must be a positive integer")
	}

	limit, err := positiveQueryInt(c.Query("limit"), defaultLimit)
	if err != nil || limit > maxLimit {
		return 0, 0, errors.New("limit must be an integer between 1 and 100")
	}
	if int64(page-1)*int64(limit) > maxPageOffset {
		return 0, 0, errors.New("page is too large")
	}
	return page, limit, nil
}

func positiveQueryInt(value string, defaultValue int) (int, error) {
	if value == "" {
		return defaultValue, nil
	}
	number, err := strconv.Atoi(value)
	if err != nil || number <= 0 {
		return 0, errors.New("value must be a positive integer")
	}
	return number, nil
}

func writeError(
	c *fiber.Ctx,
	status int,
	code,
	message string,
	details map[string]string,
) error {
	return c.Status(status).JSON(models.ErrorResponse{
		Error: models.ErrorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}
