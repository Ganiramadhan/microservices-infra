package proxy

import (
	"gateway/internal/config"
	"gateway/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

type ProductProxy struct {
	handler    ProxyHandler
	productURL string
	authURL    string
	cfg        *config.Config
}

func NewProductProxy(handler ProxyHandler, cfg *config.Config) *ProductProxy {
	return &ProductProxy{
		handler:    handler,
		productURL: cfg.Services.ProductService.URL,
		authURL:    cfg.Services.AuthService.URL,
		cfg:        cfg,
	}
}

func (p *ProductProxy) SetupRoutes(apiV1 fiber.Router) {
	productGroup := apiV1.Group("/products")
	productGroup.Use(middleware.NewAuthMiddleware(p.authURL))

	productGroup.Get("", func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.productURL, "")
	})
	productGroup.Get("/:id", func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.productURL, "")
	})
	productGroup.Post("", func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.productURL, "")
	})
	productGroup.Put("/:id", func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.productURL, "")
	})
	productGroup.Delete("/:id", func(c *fiber.Ctx) error {
		return p.handler.ProxyRequest(c, p.productURL, "")
	})
}
