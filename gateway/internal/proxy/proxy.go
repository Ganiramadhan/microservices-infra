package proxy

import (
	"gateway/internal/config"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, cfg *config.Config) {
	apiV1 := app.Group("/api/v1")

	handler := NewProxyHandler()

	// Setup auth routes
	authProxy := NewAuthProxy(handler, cfg)
	authProxy.SetupRoutes(apiV1)

	// Setup product routes
	productProxy := NewProductProxy(handler, cfg)
	productProxy.SetupRoutes(apiV1)
}
