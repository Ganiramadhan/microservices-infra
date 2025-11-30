package middleware

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
	MaxAge           int
}

func DefaultCORSConfig() CORSConfig {
	return CORSConfig{
		AllowedOrigins: []string{
			"http://localhost:3000",
			"*", // Allow all origins for development - REMOVE in production
		},
		AllowedMethods: []string{
			"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH", "HEAD",
		},
		AllowedHeaders: []string{
			"Origin", "Content-Type", "Accept", "Authorization",
			"X-Requested-With", "X-User-ID", "X-User-Email",
			"ngrok-skip-browser-warning", "Cache-Control", "Pragma",
		},
		AllowCredentials: true,
		MaxAge:           86400, // 24 hours
	}
}

func CORSMiddleware(config ...CORSConfig) fiber.Handler {
	cfg := DefaultCORSConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return func(c *fiber.Ctx) error {
		origin := c.Get("Origin")
		method := c.Method()

		// Always set CORS headers, even if origin is empty
		if origin != "" {
			if isOriginAllowed(origin, cfg.AllowedOrigins) {
				c.Set("Access-Control-Allow-Origin", origin)
			} else {
				for _, allowed := range cfg.AllowedOrigins {
					if allowed == "*" {
						c.Set("Access-Control-Allow-Origin", origin)
						break
					}
				}
			}
		} else {
			c.Set("Access-Control-Allow-Origin", "*")
		}

		c.Set("Access-Control-Allow-Methods", strings.Join(cfg.AllowedMethods, ", "))
		c.Set("Access-Control-Allow-Headers", strings.Join(cfg.AllowedHeaders, ", "))
		c.Set("Access-Control-Expose-Headers", "Content-Length,X-Request-ID")

		if cfg.AllowCredentials {
			c.Set("Access-Control-Allow-Credentials", "true")
		}

		if cfg.MaxAge > 0 {
			c.Set("Access-Control-Max-Age", strconv.Itoa(cfg.MaxAge))
		}

		// Handle preflight requests
		if method == "OPTIONS" {
			c.Set("Content-Length", "0")
			return c.SendStatus(fiber.StatusNoContent)
		}

		return c.Next()
	}
}

func isOriginAllowed(origin string, allowedOrigins []string) bool {
	for _, allowed := range allowedOrigins {
		if allowed == "*" {
			return true
		}
		if origin == allowed {
			return true
		}
		if strings.HasPrefix(allowed, "*.") {
			domain := strings.TrimPrefix(allowed, "*.")
			if strings.HasSuffix(origin, domain) {
				return true
			}
		}
	}
	return false
}
