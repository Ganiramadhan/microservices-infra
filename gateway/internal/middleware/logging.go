package middleware

import (
	"context"
	"fmt"
	"time"

	"gateway/internal/clients"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const (
	headerRequestID = "X-Request-ID"
	headerUserAgent = "User-Agent"

	logTimeout = 3 * time.Second
)

var skipPaths = map[string]bool{
	"/health":      true,
	"/metrics":     true,
	"/favicon.ico": true,
}

type LoggingMiddleware struct {
	logClient   *clients.LogServiceClient
	serviceName string
}

func NewLoggingMiddleware(logServiceAddr, serviceName string) (*LoggingMiddleware, error) {
	client, err := clients.NewLogServiceClient(logServiceAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to create log service client: %w", err)
	}

	return &LoggingMiddleware{
		logClient:   client,
		serviceName: serviceName,
	}, nil
}

func (m *LoggingMiddleware) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if m.shouldSkipLogging(c.Path()) {
			return c.Next()
		}

		start := time.Now()
		requestID := m.getOrCreateRequestID(c)

		err := c.Next()

		duration := time.Since(start)
		statusCode := c.Response().StatusCode()

		errorMessage := ""
		if err != nil {
			errorMessage = err.Error()
		}

		go m.sendLog(context.Background(), &clients.LogData{
			ServiceName:  m.serviceName,
			Endpoint:     c.Path(),
			Method:       c.Method(),
			RequestID:    requestID,
			IPAddress:    c.IP(),
			UserAgent:    c.Get(headerUserAgent),
			RequestBody:  "",
			ResponseBody: "",
			StatusCode:   int32(statusCode),
			DurationMs:   duration.Milliseconds(),
			ErrorMessage: errorMessage,
			LogLevel:     m.getLogLevel(statusCode),
			Metadata: map[string]string{
				"protocol": c.Protocol(),
				"host":     c.Hostname(),
			},
		})

		return err
	}
}

func (m *LoggingMiddleware) shouldSkipLogging(path string) bool {
	return skipPaths[path]
}

func (m *LoggingMiddleware) getOrCreateRequestID(c *fiber.Ctx) string {
	requestID := c.Get(headerRequestID)
	if requestID == "" {
		requestID = uuid.New().String()
		c.Set(headerRequestID, requestID)
	}
	return requestID
}

func (m *LoggingMiddleware) sendLog(ctx context.Context, logData *clients.LogData) {
	ctx, cancel := context.WithTimeout(ctx, logTimeout)
	defer cancel()

	if err := m.logClient.SendLog(ctx, logData); err != nil {
		fmt.Printf("[WARN] Failed to send log to log service: %v\n", err)
	}
}

func (m *LoggingMiddleware) getLogLevel(statusCode int) string {
	if statusCode >= 500 {
		return "ERROR"
	} else if statusCode >= 400 {
		return "WARN"
	}
	return "INFO"
}

func (m *LoggingMiddleware) Close() error {
	if m.logClient != nil {
		return m.logClient.Close()
	}
	return nil
}
