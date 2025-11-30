package middleware

import (
	"gateway/internal/constants"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

type RateLimiterConfig struct {
	Max        int           `json:"max"`
	Expiration time.Duration `json:"expiration"`
	Name       string        `json:"name"`
}

func GlobalRateLimiterConfig() RateLimiterConfig {
	return RateLimiterConfig{
		Max:        constants.GlobalMaxRequests,
		Expiration: constants.GlobalRateLimitWindow * time.Second,
		Name:       "global",
	}
}

func AuthRateLimiterConfig() RateLimiterConfig {
	return RateLimiterConfig{
		Max:        constants.AuthMaxRequests,
		Expiration: constants.AuthRateLimitWindow * time.Second,
		Name:       "auth",
	}
}

func LoginRateLimiterConfig() RateLimiterConfig {
	return RateLimiterConfig{
		Max:        constants.LoginMaxRequests,
		Expiration: constants.LoginRateLimitWindow * time.Second,
		Name:       "login",
	}
}

func CreateRateLimiterMiddleware(cfgs ...RateLimiterConfig) fiber.Handler {
	cfg := GlobalRateLimiterConfig()
	if len(cfgs) > 0 {
		cfg = cfgs[0]
	}

	return limiter.New(limiter.Config{
		Max:               cfg.Max,
		Expiration:        cfg.Expiration,
		LimiterMiddleware: limiter.FixedWindow{},
		KeyGenerator: func(c *fiber.Ctx) string {
			if userID := c.Get(constants.HeaderUserID); userID != "" {
				return "user:" + userID + ":" + cfg.Name
			}
			return "ip:" + c.IP() + ":" + cfg.Name
		},
		LimitReached: func(c *fiber.Ctx) error {
			now := time.Now()

			windowSizeSeconds := int64(cfg.Expiration.Seconds())
			currentWindow := now.Unix() / windowSizeSeconds
			nextWindowStart := (currentWindow + 1) * windowSizeSeconds
			retryAfter := int(nextWindowStart - now.Unix())

			if retryAfter <= 0 {
				retryAfter = 1
			}

			// Set retry-after header
			c.Set(constants.HeaderRetryAfter, strconv.Itoa(retryAfter))

			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"status":  constants.ResponseTypeError,
				"code":    fiber.StatusTooManyRequests,
				"message": constants.MsgRateLimitExceeded,
				"data": fiber.Map{
					"retry_after_seconds": retryAfter,
					"limit_type":          cfg.Name,
					"max_requests":        cfg.Max,
				},
			})
		},
	})
}

func RateLimiter() fiber.Handler {
	return CreateRateLimiterMiddleware()
}

func AuthRateLimiter() fiber.Handler {
	return CreateRateLimiterMiddleware(AuthRateLimiterConfig())
}

func LoginRateLimiter() fiber.Handler {
	return CreateRateLimiterMiddleware(LoginRateLimiterConfig())
}
