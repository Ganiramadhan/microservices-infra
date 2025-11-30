package main

import (
	"auth-service/internal/config"
	"auth-service/internal/constants"
	"auth-service/internal/database"
	"auth-service/internal/handlers"
	"auth-service/internal/repository"
	"auth-service/internal/routes"
	"auth-service/internal/service"
	"auth-service/pkg/broker"
	"auth-service/pkg/jwt"
	"log"
	"os"
	"path/filepath"

	grpcClient "auth-service/api/grpc"
	_ "auth-service/docs"
	"auth-service/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

// @title Auth Service API
// @version 1.0
// @description Microservice for authentication and user management with JWT and RabbitMQ
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8001
// @BasePath /api/v1
// @schemes http https

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	loadEnvFile()

	cfg := config.Load()

	appLogger := logrus.New()
	appLogger.SetFormatter(&logrus.JSONFormatter{})
	appLogger.SetOutput(os.Stdout)
	appLogger.SetLevel(logrus.InfoLevel)

	db, err := database.InitDB(database.LoadFromConfig(cfg))
	if err != nil {
		appLogger.Fatalf("Failed to connect to database: %v", err)
	}

	jwtManager := jwt.NewJWTManager(
		cfg.JWT.Secret,
		cfg.JWT.AccessTokenExpiry,
		cfg.JWT.RefreshTokenExpiry,
	)

	var rabbitMQ *broker.RabbitMQ
	if cfg.RabbitMQ.URL != "" {
		rabbitMQ, err = broker.NewRabbitMQ(cfg.RabbitMQ.URL)
		if err != nil {
			appLogger.Warnf("Failed to connect to RabbitMQ, continuing without message broker: %v", err)
			rabbitMQ = nil
		} else {
			appLogger.Info("Successfully connected to RabbitMQ")
			defer rabbitMQ.Close()
		}
	}

	userRepo := repository.NewUserRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)

	authService := service.NewAuthService(userRepo, refreshTokenRepo, jwtManager, rabbitMQ)
	userService := service.NewUserService(userRepo, rabbitMQ)

	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)

	var logClient *grpcClient.LogClient
	if cfg.LogService.GRPCAddress != "" {
		logClient, err = grpcClient.NewLogClient(cfg.LogService.GRPCAddress)
		if err != nil {
			appLogger.Warnf("Failed to connect to log service, continuing without logging: %v", err)
			logClient = nil
		} else {
			appLogger.Info("Successfully connected to log service")
			defer logClient.Close()
		}
	}

	app := fiber.New(fiber.Config{
		AppName:      constants.ServiceNameAuth + " v1.0.0",
		BodyLimit:    10 * 1024 * 1024, // 10MB
		ErrorHandler: customErrorHandler,
	})

	if logClient != nil {
		loggingMiddleware := middleware.NewLoggingMiddleware(logClient)
		app.Use(loggingMiddleware.Handler())
	}

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "auth-service",
			"version": "1.0.0",
		})
	})

	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	routes.Setup(app, jwtManager, authHandler, userHandler)

	port := cfg.Server.Port
	if port == "" {
		port = "8081"
	}

	// Start gRPC server in a goroutine
	grpcPort := cfg.Server.GRPCPort
	if grpcPort == "" {
		grpcPort = "9001"
	}
	go func() {
		if err := grpcClient.StartGRPCServer(grpcPort, jwtManager); err != nil {
			appLogger.Fatalf("Failed to start gRPC server: %v", err)
		}
	}()

	appLogger.Infof("Auth Service starting on port %s", port)
	if err := app.Listen(":" + port); err != nil {
		appLogger.Fatalf("Failed to start server: %v", err)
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

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	log.Printf("Error: %v", err)

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"message": "An error occurred",
		"error":   err.Error(),
	})
}
