package routes

import (
	"auth-service/internal/handlers"
	"auth-service/internal/middleware"
	"auth-service/pkg/jwt"

	"github.com/gofiber/fiber/v2"
)

func Setup(
	app *fiber.App,
	jwtManager *jwt.JWTManager,
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
) {

	// API v1 routes
	api := app.Group("/api/v1")

	// Auth routes (public)
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.RefreshToken)
	auth.Post("/validate", authHandler.ValidateToken)

	// Auth routes (protected)
	authProtected := api.Group("/auth")
	authProtected.Use(middleware.AuthMiddleware(jwtManager))
	authProtected.Post("/logout", authHandler.Logout)

	// User routes (protected)
	users := api.Group("/users")
	users.Use(middleware.AuthMiddleware(jwtManager))

	// Profile
	users.Get("/profile", userHandler.GetProfile)
	users.Put("/profile", userHandler.UpdateProfile)
	users.Post("/change-password", userHandler.ChangePassword)

	// User management
	users.Get("", userHandler.GetUsers)
	users.Get("/:id", userHandler.GetUserByID)
	users.Put("/:id", userHandler.UpdateUser)
	users.Patch("/:id/status", userHandler.UpdateUserStatus)
	users.Delete("/:id", userHandler.DeleteUser)
}
