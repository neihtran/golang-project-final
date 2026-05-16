package middleware

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

var loginLimiter = limiter.New(limiter.Config{
	Max:        5,
	Expiration: 3 * time.Minute,
	KeyGenerator: func(c *fiber.Ctx) string {
		return c.IP()
	},
	LimitReached: func(c *fiber.Ctx) error {
		log.Printf("Limit reached for IP: %s", c.IP())
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
			"success": false,
			"message": "Too many login attempts. Please try again after 3 minutes.",
		})
	},
})

func LoginLimiter() fiber.Handler {
	return loginLimiter
}
