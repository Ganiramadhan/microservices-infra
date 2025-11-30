package middleware

import (
	"gateway/internal/config"

	"github.com/gofiber/fiber/v2"
)

type MiddlewareConfig struct {
	RateLimit  RateLimiterConfig `json:"rate_limit"`
	Auth       AuthConfig        `json:"auth"`
	CORS       CORSConfig        `json:"cors"`
	EnableAuth bool              `json:"enable_auth"`
}

func DefaultMiddlewareConfig(cfg *config.Config) MiddlewareConfig {
	authConfig := DefaultAuthConfig()
	if cfg != nil && cfg.Services.AuthService.URL != "" {
		authConfig.AuthServiceURL = cfg.Services.AuthService.URL
	}

	return MiddlewareConfig{
		RateLimit:  GlobalRateLimiterConfig(),
		Auth:       authConfig,
		CORS:       DefaultCORSConfig(),
		EnableAuth: true,
	}
}

type middlewareManager struct {
	config MiddlewareConfig
}

func MiddlewareManager(cfg *config.Config) *middlewareManager {
	return &middlewareManager{
		config: DefaultMiddlewareConfig(cfg),
	}
}

func (m *middlewareManager) SetupMiddlewares(app *fiber.App) {
	app.Use(CORSMiddleware(m.config.CORS))
	app.Use(CreateRateLimiterMiddleware(m.config.RateLimit))
}
