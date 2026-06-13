package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func ErrorHandler(logger *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		status := fiber.StatusInternalServerError
		message := "internal server error"
		code := "internal_error"

		var fiberError *fiber.Error
		if errors.As(err, &fiberError) {
			status = fiberError.Code
			message = fiberError.Message
			code = "http_error"
		}

		if status >= fiber.StatusInternalServerError {
			logger.Error("unhandled request error", zap.Error(err))
		}
		return writeError(c, status, code, message, nil)
	}
}
