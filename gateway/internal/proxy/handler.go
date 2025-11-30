package proxy

import (
	"bytes"
	"gateway/internal/constants"
	"io"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
)

type ProxyHandler interface {
	ProxyRequest(c *fiber.Ctx, targetURL, prefix string) error
}

type DefaultProxyHandler struct{}

func NewProxyHandler() ProxyHandler {
	return &DefaultProxyHandler{}
}

func (h *DefaultProxyHandler) ProxyRequest(c *fiber.Ctx, targetURL, prefix string) error {
	path := c.Path()
	if prefix != "" {
		path = prefix + path
	}

	query := c.Request().URI().QueryString()
	fullURL := targetURL + path
	if len(query) > 0 {
		fullURL += "?" + string(query)
	}

	var body io.Reader
	if c.Body() != nil {
		body = bytes.NewReader(c.Body())
	}

	req, err := http.NewRequest(c.Method(), fullURL, body)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  constants.ResponseTypeError,
			"code":    fiber.StatusInternalServerError,
			"message": constants.MsgProxyRequestFailed,
		})
	}

	c.Request().Header.VisitAll(func(key, value []byte) {
		req.Header.Set(string(key), string(value))
	})

	client := &http.Client{
		Timeout: constants.ProxyTimeout * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"status":  constants.ResponseTypeError,
			"code":    fiber.StatusBadGateway,
			"message": constants.MsgProxyServiceUnavailable,
		})
	}
	defer resp.Body.Close()

	for key, values := range resp.Header {
		for _, value := range values {
			c.Set(key, value)
		}
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  constants.ResponseTypeError,
			"code":    fiber.StatusInternalServerError,
			"message": constants.MsgProxyReadFailed,
		})
	}

	c.Status(resp.StatusCode)
	return c.Send(respBody)
}
