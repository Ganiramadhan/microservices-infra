package middleware

import (
	"context"
	"product-service/internal/constants"
	"strings"
	"time"

	grpc "product-service/api/grpc"

	"github.com/gofiber/fiber/v2"
)

type AuthMiddleware struct {
	authClient *grpc.AuthClient
}

func NewAuthMiddleware(authClient *grpc.AuthClient) *AuthMiddleware {
	return &AuthMiddleware{
		authClient: authClient,
	}
}

func (m *AuthMiddleware) Authenticate() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get(constants.HeaderAuthorization)
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"code":    fiber.StatusUnauthorized,
				"message": constants.MsgAuthHeaderRequired,
			})
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"code":    fiber.StatusUnauthorized,
				"message": constants.MsgInvalidAuthHeader,
			})
		}

		token := parts[1]

		// Validate token via gRPC
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		resp, err := m.authClient.ValidateToken(ctx, token)
		if err != nil || !resp.Valid {
			errorMsg := constants.MsgInvalidToken
			if resp != nil && resp.ErrorMessage != "" {
				errorMsg = resp.ErrorMessage
			}
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  "error",
				"code":    fiber.StatusUnauthorized,
				"message": errorMsg,
			})
		}

		// Store user information in context
		c.Locals("user_id", resp.UserId)
		c.Locals("user_email", resp.Email)
		c.Locals("user_name", resp.Name)

		return c.Next()
	}
}
