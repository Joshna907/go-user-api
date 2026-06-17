package routes

import (
	"github.com/ganesh/go-user-api/internal/handler"
	"github.com/gofiber/fiber/v2"
)

// Setup registers all application routes.
func Setup(app *fiber.App, h *handler.UserHandler) {
	// Health check — useful for Docker healthcheck and load balancers
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// User routes
	users := app.Group("/users")
	users.Post("/", h.CreateUser)
	users.Get("/", h.ListUsers)
	users.Get("/:id", h.GetUser)
	users.Put("/:id", h.UpdateUser)
	users.Delete("/:id", h.DeleteUser)
}
