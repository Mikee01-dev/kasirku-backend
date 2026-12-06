package route

import (
	"errors"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
	"github.com/Mikee01-dev/kasirku-backend/app/service"
	"github.com/Mikee01-dev/kasirku-backend/helper"
	"github.com/gofiber/fiber/v2"
)

type TransactionRoute struct {
	service *service.TransactionService
}

func NewTransactionRoute(s *service.TransactionService) *TransactionRoute {
	return &TransactionRoute{service: s}
}

func (r *TransactionRoute) RegisterRoutes(router fiber.Router, authenticate fiber.Handler) {
	transactions := router.Group("/transactions", authenticate)
	transactions.Post("/", r.createTransaction)
}

func (r *TransactionRoute) createTransaction(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(int64)
	if !ok {
		return helper.Fail(c, fiber.StatusUnauthorized, "User tidak valid")
	}

	var req model.Transaction
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "Format request salah")
	}
	req.UserID = userID

	if err := r.service.CreateTransaction(c.Context(), &req); err != nil {
		if errors.Is(err, model.ErrInsufficientStock) {
			return helper.Fail(c, fiber.StatusBadRequest, "Stok tidak mencukupi")
		}
		if errors.Is(err, model.ErrProductNotFound) {
			return helper.Fail(c, fiber.StatusNotFound, "Produk tidak ditemukan")
		}
		return helper.Fail(c, fiber.StatusInternalServerError, "Terjadi kesalahan server")
	}

	return helper.Success(c, fiber.StatusCreated, "Transaksi berhasil", req)
}