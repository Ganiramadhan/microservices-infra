package main

import (
	"gateway/internal/config"
	"gateway/internal/constants"
	"gateway/internal/middleware"
	"gateway/internal/proxy"
	"gateway/pkg/utils"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	utils.LoadEnvFile()
	cfg := config.Load()

	loggingMiddleware, err := middleware.NewLoggingMiddleware(cfg.LogService.LogServiceGRPC, "gateway")
	if err != nil {
		log.Printf("[WARN] Failed to initialize logging middleware: %v", err)
	}

	app := fiber.New(fiber.Config{
		AppName: constants.AppName,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}

			return c.Status(code).JSON(fiber.Map{
				"status":    constants.ResponseTypeError,
				"code":      code,
				"message":   err.Error(),
				"timestamp": time.Now().Format(time.RFC3339),
			})
		},
	})

	middlewareManager := middleware.MiddlewareManager(cfg)
	middlewareManager.SetupMiddlewares(app)

	// Security middleware
	app.Use(helmet.New(helmet.Config{
		XSSProtection:             "1; mode=block",
		ContentTypeNosniff:        "nosniff",
		XFrameOptions:             "SAMEORIGIN", // Changed from DENY to allow iframe if needed
		ReferrerPolicy:            "strict-origin-when-cross-origin",
		CrossOriginEmbedderPolicy: "require-corp",
		CrossOriginOpenerPolicy:   "same-origin",
		CrossOriginResourcePolicy: "cross-origin",
		OriginAgentCluster:        "?1",
		XDNSPrefetchControl:       "off",
		XDownloadOptions:          "noopen",
		XPermittedCrossDomain:     "none",
	}))

	app.Use(recover.New())

	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))

	// Use logging middleware to send logs to Loki
	if loggingMiddleware != nil {
		app.Use(loggingMiddleware.Handler())
	}

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  constants.HealthStatus,
			"service": constants.HealthService,
			"version": constants.AppVersion,
		})
	})

	proxy.SetupRoutes(app, cfg)

	log.Fatal(app.Listen(":" + cfg.Server.Port))
}
