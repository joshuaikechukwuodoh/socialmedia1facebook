package lib

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// General API rate limiter
func AuthRateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        5,               // max requests
		Expiration: 1 * time.Minute, // per minute
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP() // limit by IP address
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(429).JSON(fiber.Map{
				"error": "Too many requests, slow down",
			})
		},
	})
}
