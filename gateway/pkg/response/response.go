package response

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

type Response struct {
	Status    string      `json:"status"`
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp string      `json:"timestamp"`
}

func Error(c *fiber.Ctx, code int, message string, data ...interface{}) error {
	var responseData interface{}
	if len(data) > 0 {
		responseData = data[0]
	}

	return c.Status(code).JSON(Response{
		Status:    "error",
		Code:      code,
		Message:   message,
		Data:      responseData,
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

func Unauthorized(c *fiber.Ctx, message ...string) error {
	msg := "Unauthorized"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(c, fiber.StatusUnauthorized, msg)
}

func Forbidden(c *fiber.Ctx, message ...string) error {
	msg := "Forbidden"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(c, fiber.StatusForbidden, msg)
}

func NotFound(c *fiber.Ctx, message ...string) error {
	msg := "Resource not found"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(c, fiber.StatusNotFound, msg)
}

func InternalServerError(c *fiber.Ctx, message ...string) error {
	msg := "Internal server error"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(c, fiber.StatusInternalServerError, msg)
}
