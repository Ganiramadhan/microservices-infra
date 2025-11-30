package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"gateway/internal/constants"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type AuthConfig struct {
	AuthServiceURL string
	SkipPaths      []string
	Timeout        time.Duration
}

type Role struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type User struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Name        string   `json:"name"`
	Phone       string   `json:"phone"`
	IsActive    bool     `json:"is_active"`
	Roles       []Role   `json:"roles"`
	Permissions []string `json:"permissions"`
}

type ValidateResponse struct {
	User  User `json:"user"`
	Valid bool `json:"valid"`
}

type StandardAPIResponse struct {
	Status  string      `json:"status"`
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func DefaultAuthConfig() AuthConfig {
	return AuthConfig{
		SkipPaths: constants.AuthSkipPaths,
		Timeout:   constants.AuthServiceTimeout * time.Second,
	}
}

func NewAuthMiddleware(authServiceURL string, config ...AuthConfig) fiber.Handler {
	cfg := DefaultAuthConfig()
	cfg.AuthServiceURL = authServiceURL

	if len(config) > 0 {
		if config[0].SkipPaths != nil {
			cfg.SkipPaths = config[0].SkipPaths
		}
		if config[0].Timeout > 0 {
			cfg.Timeout = config[0].Timeout
		}
	}

	return func(c *fiber.Ctx) error {
		for _, path := range cfg.SkipPaths {
			if strings.HasPrefix(c.Path(), path) {
				return c.Next()
			}
		}

		authHeader := c.Get(constants.HeaderAuthorization)
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  constants.ResponseTypeError,
				"code":    fiber.StatusUnauthorized,
				"message": constants.MsgAuthHeaderRequired,
				"data":    nil,
			})
		}

		token := extractToken(authHeader)
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  constants.ResponseTypeError,
				"code":    fiber.StatusUnauthorized,
				"message": constants.MsgAuthHeaderInvalid,
				"data":    nil,
			})
		}

		user, err := validateToken(token, cfg)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"status":  constants.ResponseTypeError,
				"code":    fiber.StatusUnauthorized,
				"message": constants.MsgTokenInvalidOrExpired,
				"data":    nil,
			})
		}

		roleNames := make([]string, len(user.Roles))
		for i, role := range user.Roles {
			roleNames[i] = role.Name
		}

		c.Locals("user", user)
		c.Locals("user_id", user.ID)
		c.Locals("user_email", user.Email)
		c.Locals("user_roles", roleNames)
		c.Locals("user_permissions", user.Permissions)

		c.Set(constants.HeaderUserID, user.ID)
		c.Set(constants.HeaderUserEmail, user.Email)
		c.Set(constants.HeaderUserUsername, user.Username)

		if len(roleNames) > 0 {
			c.Set(constants.HeaderUserRoles, strings.Join(roleNames, ","))
		}
		if len(user.Permissions) > 0 {
			c.Set(constants.HeaderUserPermissions, strings.Join(user.Permissions, ","))
		}

		return c.Next()
	}
}

func extractToken(authHeader string) string {
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	return authHeader
}

func validateToken(token string, config AuthConfig) (*User, error) {
	validateReq := map[string]string{
		"token": token,
	}

	jsonData, err := json.Marshal(validateReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal validation request: %w", err)
	}

	client := &http.Client{Timeout: config.Timeout}
	validateURL := fmt.Sprintf("%s/api/v1/auth/validate", config.AuthServiceURL)

	resp, err := client.Post(validateURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("auth service request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth service returned status %d", resp.StatusCode)
	}

	var standardResp StandardAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&standardResp); err != nil {
		return nil, fmt.Errorf("failed to decode validation response: %w", err)
	}

	if standardResp.Status != "success" {
		return nil, fmt.Errorf("token validation failed: %s", standardResp.Message)
	}

	dataBytes, err := json.Marshal(standardResp.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal response data: %w", err)
	}

	var validateResp ValidateResponse
	if err := json.Unmarshal(dataBytes, &validateResp); err != nil {
		return nil, fmt.Errorf("failed to decode response data: %w", err)
	}

	if !validateResp.Valid {
		return nil, fmt.Errorf("token is invalid")
	}

	return &validateResp.User, nil
}
