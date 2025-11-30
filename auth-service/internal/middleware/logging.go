package middleware

import (
	"context"
	"fmt"
	"time"

	grpcClient "auth-service/api/grpc"
	pb "auth-service/api/grpc/proto/log"
	"auth-service/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type LoggingMiddleware struct {
	logClient *grpcClient.LogClient
}

func NewLoggingMiddleware(logClient *grpcClient.LogClient) *LoggingMiddleware {
	return &LoggingMiddleware{
		logClient: logClient,
	}
}

func (lm *LoggingMiddleware) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if lm.logClient == nil {
			return c.Next()
		}

		path := c.Path()
		if path == "/health" || path == "/swagger" || len(path) > 8 && path[:8] == "/swagger" {
			return c.Next()
		}

		requestID := uuid.New().String()
		c.Locals("requestID", requestID)

		var requestBody string
		if c.Body() != nil && len(c.Body()) > 0 && len(c.Body()) < 10000 {
			requestBody = utils.MaskSensitiveData(string(c.Body()))
		}

		start := time.Now()

		err := c.Next()
		duration := time.Since(start)

		userID := ""
		if uid := c.Locals("userID"); uid != nil {
			userID = fmt.Sprintf("%v", uid)
		}

		logLevel := "INFO"
		errorMessage := ""
		if err != nil {
			logLevel = "ERROR"
			errorMessage = err.Error()
		} else if c.Response().StatusCode() >= 400 {
			logLevel = "WARN"
			if c.Response().StatusCode() >= 500 {
				logLevel = "ERROR"
			}
		}

		responseBody := ""
		if c.Response().Body() != nil && len(c.Response().Body()) > 0 && len(c.Response().Body()) < 10000 {
			responseBody = utils.MaskSensitiveData(string(c.Response().Body()))
		}

		// Create log request
		logReq := &pb.LogRequestMessage{
			ServiceName:  "auth-service",
			Endpoint:     c.Path(),
			Method:       c.Method(),
			RequestId:    requestID,
			UserId:       userID,
			IpAddress:    c.IP(),
			UserAgent:    c.Get("User-Agent"),
			RequestBody:  requestBody,
			ResponseBody: responseBody,
			StatusCode:   int32(c.Response().StatusCode()),
			DurationMs:   duration.Milliseconds(),
			ErrorMessage: errorMessage,
			Timestamp:    time.Now().Format(time.RFC3339),
			LogLevel:     logLevel,
			Metadata:     make(map[string]string),
		}

		// Send log asynchronously (non-blocking)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()

			if err := lm.logClient.LogRequest(ctx, logReq); err != nil {
				fmt.Printf("Failed to send log to log service: %v\n", err)
			}
		}()

		return err
	}
}
