package proxy

import (
	"gateway/internal/config"
	"gateway/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

type AuthProxy struct {
	handler ProxyHandler
	authURL string
	cfg     *config.Config
}

func NewAuthProxy(handler ProxyHandler, cfg *config.Config) *AuthProxy {
	return &AuthProxy{
		handler: handler,
		authURL: cfg.Services.AuthService.URL,
		cfg:     cfg,
	}
}

func (p *AuthProxy) SetupRoutes(apiV1 fiber.Router) {
	authGroup := apiV1.Group("/auth")

	authGroup.Post("/login", middleware.LoginRateLimiter(), func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.authURL, "")
	})

	authGroup.Post("/register", middleware.AuthRateLimiter(), func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.authURL, "")
	})

	authGroup.Get("/activate", middleware.AuthRateLimiter(), func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.authURL, "")
	})

	authGroup.Post("/refresh", middleware.AuthRateLimiter(), func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.authURL, "")
	})

	authGroup.Post("/logout", middleware.AuthRateLimiter(), func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.authURL, "")
	})

	authGroup.Post("/validate", middleware.AuthRateLimiter(), func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.authURL, "")
	})

	authGroup.Post("/forgot-password", middleware.AuthRateLimiter(), func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.authURL, "")
	})

	authGroup.Post("/reset-password", middleware.AuthRateLimiter(), func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.authURL, "")
	})

	authGroup.Post("/create-password", middleware.AuthRateLimiter(), func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.authURL, "")
	})

}
