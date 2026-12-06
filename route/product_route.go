package route

import (
	"strconv"

	"github.com/Mikee01-dev/kasirku-backend/app/model"
	"github.com/Mikee01-dev/kasirku-backend/helper"
	"github.com/Mikee01-dev/kasirku-backend/middleware"
	"github.com/gofiber/fiber/v2"
)

type ProductRoute struct {
	service model.ProductService
}

func NewProductRoute(s model.ProductService) *ProductRoute {
	return &ProductRoute{service: s}
}

func (r *ProductRoute) RegisterRoutes(router fiber.Router, authenticate fiber.Handler) {
	products := router.Group("/products", authenticate)
	products.Get("/", middleware.RequireRoles(model.RoleAdmin, model.RoleCashier), r.getAll)
	products.Get("/:id", middleware.RequireRoles(model.RoleAdmin, model.RoleCashier), r.getByID)
	products.Post("/", middleware.RequireRoles(model.RoleAdmin), r.create)
	products.Put("/:id", middleware.RequireRoles(model.RoleAdmin), r.update)
	products.Delete("/:id", middleware.RequireRoles(model.RoleAdmin), r.delete)
}

// @Summary List products
// @Tags Products
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /products/ [get]
func (r *ProductRoute) getAll(c *fiber.Ctx) error {
	products, err := r.service.GetAll(c.Context(), model.ListParams{Limit: 20})
	if err != nil {
		return helper.Fail(c, 500, "Terjadi kesalahan server")
	}
	return helper.Success(c, 200, "Berhasil ambil produk", products)
}

// @Summary Get a product by ID
// @Tags Products
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /products/{id} [get]
func (r *ProductRoute) getByID(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	product, err := r.service.GetByID(c.Context(), id)
	if err != nil {
		return helper.Fail(c, 404, "Produk tidak ditemukan")
	}
	return helper.Success(c, 200, "Berhasil ambil produk", product)
}

// @Summary Create a product
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param product body model.Product true "Product"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Router /products/ [post]
func (r *ProductRoute) create(c *fiber.Ctx) error {
	var p model.Product
	if err := c.BodyParser(&p); err != nil {
		return helper.Fail(c, 400, "Format request salah")
	}
	if err := r.service.Create(c.Context(), &p); err != nil {
		return helper.Fail(c, 400, err.Error())
	}
	return helper.Success(c, 201, "Produk berhasil dibuat", p)
}

// @Summary Update a product
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Param product body model.Product true "Product"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /products/{id} [put]
func (r *ProductRoute) update(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	var p model.Product
	if err := c.BodyParser(&p); err != nil {
		return helper.Fail(c, 400, "Format request salah")
	}
	p.ID = id
	if err := r.service.Update(c.Context(), &p); err != nil {
		return helper.Fail(c, 400, err.Error())
	}
	return helper.Success(c, 200, "Produk berhasil diupdate", p)
}

// @Summary Delete a product
// @Tags Products
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /products/{id} [delete]
func (r *ProductRoute) delete(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	if err := r.service.Delete(c.Context(), id); err != nil {
		return helper.Fail(c, 404, "Produk tidak ditemukan")
	}
	return helper.Success(c, 200, "Produk berhasil dihapus", nil)
}
