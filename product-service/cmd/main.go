package main

import (
	"os"
	"path/filepath"

	grpcClient "product-service/api/grpc"
	_ "product-service/docs"
	"product-service/internal/config"
	"product-service/internal/database"
	"product-service/internal/handlers"
	"product-service/internal/middleware"
	"product-service/internal/repository"
	"product-service/internal/routes"
	service "product-service/internal/services"
	"product-service/pkg/broker"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

// @title Product Service API
// @version 1.0
// @description Product Service API for managing products
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@ganipedia.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8002
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	loadEnvFile()

	cfg := config.Load()

	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetLevel(logrus.InfoLevel)

	db, err := database.InitDB(database.LoadFromConfig(cfg))
	if err != nil {
		logrus.Fatalf("Failed to connect to database: %v", err)
	}

	var logClient *grpcClient.LogClient
	if cfg.LogService.GRPCAddress != "" {
		logClient, err = grpcClient.NewLogClient(cfg.LogService.GRPCAddress)
		if err != nil {
			logrus.Warnf("Failed to connect to log service: %v", err)
		} else {
			logrus.Info("Connected to log service via gRPC")
			defer logClient.Close()
		}
	}

	// Initialize Auth Client for token validation
	var authClient *grpcClient.AuthClient
	if cfg.AuthService.GRPCAddress != "" {
		authClient, err = grpcClient.NewAuthClient(cfg.AuthService.GRPCAddress)
		if err != nil {
			logrus.Fatalf("Failed to connect to auth service: %v", err)
		}
		logrus.Info("Connected to auth service via gRPC")
		defer authClient.Close()
	}

	// Initialize RabbitMQ
	var rabbitMQ *broker.RabbitMQ
	if cfg.RabbitMQ.URL != "" {
		rabbitMQ, err = broker.NewRabbitMQ(cfg.RabbitMQ.URL)
		if err != nil {
			logrus.Warnf("Failed to connect to RabbitMQ, continuing without message broker: %v", err)
			rabbitMQ = nil
		} else {
			logrus.Info("Connected to RabbitMQ")
			defer rabbitMQ.Close()
		}
	}

	productRepo := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepo, rabbitMQ)
	productHandler := handlers.NewProductHandler(productService)

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"success": false,
				"message": err.Error(),
			})
		},
	})

	// Create auth middleware
	authMiddleware := middleware.NewAuthMiddleware(authClient)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "product-service",
			"version": "1.0.0",
		})
	})

	// Swagger documentation
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	// Setup routes
	routes.SetupRoutes(app, productHandler, logClient, authMiddleware)

	port := cfg.Server.Port
	if port == "" {
		port = "8002"
	}

	logrus.Infof("Starting product-service on port %s", port)
	if err := app.Listen(":" + port); err != nil {
		logrus.Fatalf("Failed to start server: %v", err)
	}
}

func loadEnvFile() {
	logger := logrus.New()
	logger.SetFormatter(&logrus.TextFormatter{})
	logger.SetOutput(os.Stdout)

	env := os.Getenv("GO_ENV")
	if env == "" {
		env = "dev"
	}

	execDir, err := os.Getwd()
	if err != nil {
		logger.Warnf("Could not get working directory: %v", err)
		return
	}

	envFile := filepath.Join(execDir, "envs", ".env."+env)
	if err := godotenv.Load(envFile); err != nil {
		logger.Warnf("Could not load environment file %s: %v", envFile, err)
	} else {
		logger.Infof("Environment loaded from file %s", envFile)
	}
}
