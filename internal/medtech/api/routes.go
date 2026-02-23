package api

import (
	"github.com/gofiber/fiber/v2"

	apiuser "github.com/lawrencemichaelmargaja/medtech/internal/medtech/api/user"
)

func RegisterRoutes(app *fiber.App, userHandler *apiuser.Handler) {
	users := app.Group("/users")
	users.Post("/", userHandler.Create)
	users.Get("/", userHandler.List)
	users.Get("/:id", userHandler.Get)
	users.Patch("/:id", userHandler.Update)
	users.Delete("/:id", userHandler.Delete)
}
