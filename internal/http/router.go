package http

import (
	"subscription-aggregator/internal/http/handlers"
	"subscription-aggregator/internal/http/middleware"

	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/gofiber/swagger"
)

func Register(app *fiber.App, h *handlers.SubscriptionHandler) {
	app.Use(middleware.RequestID())

	app.Get("/swagger/*", fiberSwagger.HandlerDefault)

	v1 := app.Group("/api/v1")

	subs := v1.Group("/subscriptions")
	subs.Post("/", h.Create)
	subs.Get("/", h.List)
	subs.Get("/total", h.Total)

	subs.Get("/:id", h.Get)
	subs.Put("/:id", h.Put)
	subs.Patch("/:id", h.Patch)
	subs.Delete("/:id", h.Delete)
}
