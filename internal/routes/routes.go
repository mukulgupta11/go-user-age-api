package routes

import (
	"github.com/example/user-age-api/internal/handler"
	appmiddleware "github.com/example/user-age-api/internal/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"
)

func Register(app *fiber.App, userHandler *handler.UserHandler, logger *zap.Logger) {
	app.Use(recover.New())
	app.Use(appmiddleware.RequestID())
	app.Use(appmiddleware.RequestLogger(logger))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	users := app.Group("/users")
	users.Post("/", userHandler.Create)
	users.Get("/", userHandler.List)
	users.Get("/:id", userHandler.GetByID)
	users.Put("/:id", userHandler.Update)
	users.Delete("/:id", userHandler.Delete)
}
