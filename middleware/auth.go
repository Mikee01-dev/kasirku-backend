package middleware

import (
	"strings"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
	"github.com/Mikee01-dev/kasirku-backend/helper"
	"github.com/gofiber/fiber/v2"
)

func Authenticate(tokens model.TokenAuthenticator) fiber.Handler {
	return func(c *fiber.Ctx) error {
		parts := strings.Fields(c.Get(fiber.HeaderAuthorization))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return helper.Fail(c, fiber.StatusUnauthorized, "Token autentikasi diperlukan")
		}

		identity, err := tokens.ParseAccessToken(parts[1])
		if err != nil {
			return helper.Fail(c, fiber.StatusUnauthorized, "Token tidak valid atau kedaluwarsa")
		}
		c.Locals("userID", identity.UserID)
		c.Locals("userRole", identity.Role)
		return c.Next()
	}
}

func RequireRoles(roles ...string) fiber.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(c *fiber.Ctx) error {
		role, ok := c.Locals("userRole").(string)
		if !ok {
			return helper.Fail(c, fiber.StatusUnauthorized, "Autentikasi diperlukan")
		}
		if _, ok := allowed[role]; !ok {
			return helper.Fail(c, fiber.StatusForbidden, "Akses ditolak")
		}
		return c.Next()
	}
}
