package route

import (
	"errors"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
	"github.com/Mikee01-dev/kasirku-backend/helper"
	"github.com/gofiber/fiber/v2"
)

type AuthRoute struct {
	service model.AuthService
}

type RegisterRequest struct {
	Name     string `json:"name" example:"Rafael"`
	Email    string `json:"email" example:"rafael@example.com"`
	Password string `json:"password" example:"password-kuat"`
}

type LoginRequest struct {
	Email    string `json:"email" example:"rafael@example.com"`
	Password string `json:"password" example:"password-kuat"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type AuthResponse struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    model.TokenPair `json:"data"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func NewAuthRoute(s model.AuthService) *AuthRoute {
	return &AuthRoute{service: s}
}

func (r *AuthRoute) RegisterRoutes(router fiber.Router) {
	auth := router.Group("/auth")
	auth.Post("/register", r.register)
	auth.Post("/login", r.login)
	auth.Post("/refresh", r.refresh)
	auth.Post("/logout", r.logout)
}

// @Summary Register a cashier account
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration details"
// @Success 201 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /auth/register [post]
func (r *AuthRoute) register(c *fiber.Ctx) error {
	var request RegisterRequest
	if err := c.BodyParser(&request); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "Format request salah")
	}
	pair, err := r.service.Register(c.Context(), request.Name, request.Email, request.Password)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrInvalidAuthInput):
			return helper.Fail(c, fiber.StatusBadRequest, "Data registrasi tidak valid")
		case errors.Is(err, model.ErrEmailAlreadyExists):
			return helper.Fail(c, fiber.StatusConflict, "Email sudah terdaftar")
		default:
			return helper.Fail(c, fiber.StatusInternalServerError, "Terjadi kesalahan server")
		}
	}
	return helper.Success(c, fiber.StatusCreated, "Registrasi berhasil", pair)
}

// @Summary Login
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/login [post]
func (r *AuthRoute) login(c *fiber.Ctx) error {
	var request LoginRequest
	if err := c.BodyParser(&request); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "Format request salah")
	}
	pair, err := r.service.Login(c.Context(), request.Email, request.Password)
	if err != nil {
		if errors.Is(err, model.ErrInvalidCredentials) {
			return helper.Fail(c, fiber.StatusUnauthorized, "Email atau password salah")
		}
		return helper.Fail(c, fiber.StatusInternalServerError, "Terjadi kesalahan server")
	}
	return helper.Success(c, fiber.StatusOK, "Login berhasil", pair)
}

// @Summary Rotate refresh token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body RefreshRequest true "Refresh token"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/refresh [post]
func (r *AuthRoute) refresh(c *fiber.Ctx) error {
	var request RefreshRequest
	if err := c.BodyParser(&request); err != nil || request.RefreshToken == "" {
		return helper.Fail(c, fiber.StatusBadRequest, "Refresh token diperlukan")
	}
	pair, err := r.service.Refresh(c.Context(), request.RefreshToken)
	if err != nil {
		if errors.Is(err, model.ErrInvalidToken) || errors.Is(err, model.ErrUserNotFound) {
			return helper.Fail(c, fiber.StatusUnauthorized, "Refresh token tidak valid atau kedaluwarsa")
		}
		return helper.Fail(c, fiber.StatusInternalServerError, "Terjadi kesalahan server")
	}
	return helper.Success(c, fiber.StatusOK, "Token berhasil diperbarui", pair)
}

// @Summary Revoke refresh token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body RefreshRequest true "Refresh token"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/logout [post]
func (r *AuthRoute) logout(c *fiber.Ctx) error {
	var request RefreshRequest
	if err := c.BodyParser(&request); err != nil || request.RefreshToken == "" {
		return helper.Fail(c, fiber.StatusBadRequest, "Refresh token diperlukan")
	}
	if err := r.service.Logout(c.Context(), request.RefreshToken); err != nil {
		if errors.Is(err, model.ErrInvalidToken) {
			return helper.Fail(c, fiber.StatusUnauthorized, "Refresh token tidak valid atau kedaluwarsa")
		}
		return helper.Fail(c, fiber.StatusInternalServerError, "Terjadi kesalahan server")
	}
	return helper.Success(c, fiber.StatusOK, "Logout berhasil", nil)
}
