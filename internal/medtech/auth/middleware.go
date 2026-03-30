package auth

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

// contextKey is used to store claims in Fiber's context.
const contextKey = "user_claims"

// Middleware returns a Fiber middleware that validates JWT tokens.
func Middleware(j *JWT) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. Get the Authorization header.
		header := c.Get("Authorization")
		if header == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "missing authorization header",
			})
		}

		// 2. Check that it starts with "Bearer ".
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid authorization format, expected: Bearer <token>",
			})
		}

		// 3. Validate the token.
		claims, err := j.ValidateToken(parts[1])
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid or expired token",
			})
		}

		// 4. Attach claims to the request context so handlers can access them.
		c.Locals(contextKey, claims)

		// 5. Continue to the handler.
		return c.Next()
	}
}

// RequireRole returns a middleware that checks if the user has one of the allowed roles.
// Must be used AFTER Middleware (so claims are already in context).
func RequireRole(roles ...string) fiber.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}

	return func(c *fiber.Ctx) error {
		claims := GetClaims(c)
		if claims == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "unauthorized",
			})
		}

		if !allowed[claims.Role] {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "you do not have permission to access this resource",
			})
		}

		return c.Next()
	}
}

// GetClaims retrieves the JWT claims from the request context.
// Call this from your handlers to get the authenticated user's info.
func GetClaims(c *fiber.Ctx) *Claims {
	claims, ok := c.Locals(contextKey).(*Claims)
	if !ok {
		return nil
	}
	return claims
}
