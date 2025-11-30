package middleware

import (
	"context"
	grpcClient "product-service/api/grpc"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

func LoggingMiddleware(logClient *grpcClient.LogClient) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Path() == "/health" || c.Path() == "/swagger/*" {
			return c.Next()
		}

		start := time.Now()
		requestID := uuid.New().String()

		c.Locals("request_id", requestID)

		var requestBody string
		if c.Body() != nil {
			requestBody = string(c.Body())
		}

		err := c.Next()

		duration := time.Since(start)

		responseBody := ""
		if body := c.Locals("response_body"); body != nil {
			if b, ok := body.([]byte); ok {
				responseBody = string(b)
			}
		}

		go func() {
			defer func() {
				if r := recover(); r != nil {
					logrus.Errorf("Recovered from panic in logging middleware: %v", r)
				}
			}()

			if logClient != nil {
				logLevel := "INFO"
				errorMessage := ""
				if err != nil {
					logLevel = "ERROR"
					errorMessage = err.Error()
				} else if c.Response().StatusCode() >= 400 {
					logLevel = "ERROR"
				}

				logReq := grpcClient.CreateLogRequest(
					"product-service",
					c.Path(),
					c.Method(),
					requestID,
					"", // userID - can be extracted from JWT if needed
					c.IP(),
					c.Get("User-Agent"),
					requestBody,
					responseBody,
					c.Response().StatusCode(),
					duration.Milliseconds(),
					errorMessage,
					logLevel,
				)

				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				defer cancel()

				if sendErr := logClient.LogRequest(ctx, logReq); sendErr != nil {
					logrus.Errorf("Failed to send log to log-service: %v", sendErr)
				}
			}
		}()

		logrus.WithFields(logrus.Fields{
			"request_id": requestID,
			"method":     c.Method(),
			"path":       c.Path(),
			"status":     c.Response().StatusCode(),
			"latency":    duration.String(),
			"client_ip":  c.IP(),
			"user_agent": c.Get("User-Agent"),
		}).Info("Request processed")

		return err
	}
}
