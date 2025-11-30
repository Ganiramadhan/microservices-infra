package routes

import (
	grpcClient "product-service/api/grpc"
	"product-service/internal/constants"
	"product-service/internal/handlers"
	"product-service/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, productHandler *handlers.ProductHandler, logClient *grpcClient.LogClient, authMiddleware *middleware.AuthMiddleware) {

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  constants.StatusOK,
			"service": constants.ServiceNameProduct,
		})
	})

	// API routes
	api := app.Group("/api/v1")
	products := api.Group("/products")
	products.Use(authMiddleware.Authenticate())
	products.Post("/", productHandler.CreateProduct)
	products.Get("/", productHandler.GetProducts)
	products.Get("/:id", productHandler.GetProduct)
	products.Put("/:id", productHandler.UpdateProduct)
	products.Delete("/:id", productHandler.DeleteProduct)
}
