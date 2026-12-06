package middleware

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
	"github.com/Mikee01-dev/kasirku-backend/app/service"
	"github.com/gofiber/fiber/v2"
)

func TestAuthenticateAndRequireRoles(t *testing.T) {
	tokens, err := service.NewTokenManager("0123456789abcdef0123456789abcdef", time.Minute, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	adminToken, _, _, _, err := tokens.Issue(1, model.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	cashierToken, _, _, _, err := tokens.Issue(2, model.RoleCashier)
	if err != nil {
		t.Fatal(err)
	}

	app := fiber.New()
	app.Get("/admin", Authenticate(tokens), RequireRoles(model.RoleAdmin), func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	tests := []struct {
		name   string
		token  string
		status int
	}{
		{name: "missing token", status: fiber.StatusUnauthorized},
		{name: "cashier forbidden", token: cashierToken, status: fiber.StatusForbidden},
		{name: "admin allowed", token: adminToken, status: fiber.StatusNoContent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/admin", nil)
			if tt.token != "" {
				request.Header.Set(fiber.HeaderAuthorization, "Bearer "+tt.token)
			}
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
			}
		})
	}
}
