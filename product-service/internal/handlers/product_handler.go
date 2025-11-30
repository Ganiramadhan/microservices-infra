package handlers

import (
	"product-service/internal/constants"
	"product-service/internal/models"
	service "product-service/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ProductHandler struct {
	service  service.ProductService
	validate *validator.Validate
}

func NewProductHandler(service service.ProductService) *ProductHandler {
	return &ProductHandler{
		service:  service,
		validate: validator.New(),
	}
}

// CreateProduct godoc
// @Summary Create a new product
// @Description Create a new product (requires authentication)
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param product body models.CreateProductRequest true "Product data"
// @Success 201 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /products [post]
func (h *ProductHandler) CreateProduct(c *fiber.Ctx) error {
	var req models.CreateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(
			fiber.StatusBadRequest,
			constants.MsgInvalidRequestBody,
		))
	}

	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(
			fiber.StatusBadRequest,
			err.Error(),
		))
	}

	userID := c.Locals("user_id").(string)
	req.CreatedBy = userID

	product, err := h.service.CreateProduct(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse(
			fiber.StatusInternalServerError,
			err.Error(),
		))
	}

	productInfo := models.ProductInfo{
		ID:          product.ID,
		Name:        product.Name,
		SKU:         product.SKU,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		Category:    product.Category,
		IsActive:    product.IsActive,
	}

	return c.Status(fiber.StatusCreated).JSON(models.CreatedResponse(
		constants.MsgProductCreated,
		productInfo,
	))
}

// GetProduct godoc
// @Summary Get product by ID
// @Description Get a product by ID (requires authentication)
// @Tags products
// @Produce json
// @Security BearerAuth
// @Param id path string true "Product ID (UUID)"
// @Success 200 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 404 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /products/{id} [get]
func (h *ProductHandler) GetProduct(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(
			fiber.StatusBadRequest,
			"Invalid product ID format",
		))
	}

	product, err := h.service.GetProductByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse(
			fiber.StatusNotFound,
			err.Error(),
		))
	}

	productInfo := models.ProductInfo{
		ID:          product.ID,
		Name:        product.Name,
		SKU:         product.SKU,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		Category:    product.Category,
		IsActive:    product.IsActive,
	}

	return c.Status(fiber.StatusOK).JSON(models.SuccessResponse(
		fiber.StatusOK,
		"Product retrieved successfully",
		productInfo,
	))
}

// GetProducts godoc
// @Summary Get all products
// @Description Get all products with pagination (requires authentication)
// @Tags products
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page size" default(10)
// @Param category query string false "Filter by category"
// @Success 200 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /products [get]
func (h *ProductHandler) GetProducts(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)
	category := c.Query("category", "")

	products, total, err := h.service.GetProducts(page, limit, category)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse(
			fiber.StatusInternalServerError,
			err.Error(),
		))
	}

	productInfos := make([]models.ProductInfo, len(products))
	for i, product := range products {
		productInfos[i] = models.ProductInfo{
			ID:          product.ID,
			Name:        product.Name,
			SKU:         product.SKU,
			Description: product.Description,
			Price:       product.Price,
			Stock:       product.Stock,
			Category:    product.Category,
			IsActive:    product.IsActive,
		}
	}

	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}

	meta := &models.Meta{
		Page:        page,
		Limit:       limit,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}

	return c.Status(fiber.StatusOK).JSON(models.PaginatedResponse(
		fiber.StatusOK,
		"Products retrieved successfully",
		productInfos,
		meta,
	))
}

// UpdateProduct godoc
// @Summary Update a product
// @Description Update a product by ID (requires authentication)
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Product ID (UUID)"
// @Param product body models.UpdateProductRequest true "Product data"
// @Success 200 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 404 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(
			fiber.StatusBadRequest,
			"Invalid product ID format",
		))
	}

	var req models.UpdateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(
			fiber.StatusBadRequest,
			"Invalid request body",
		))
	}

	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(
			fiber.StatusBadRequest,
			err.Error(),
		))
	}

	product, err := h.service.UpdateProduct(id, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse(
			fiber.StatusInternalServerError,
			err.Error(),
		))
	}

	productInfo := models.ProductInfo{
		ID:          product.ID,
		Name:        product.Name,
		SKU:         product.SKU,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		Category:    product.Category,
		IsActive:    product.IsActive,
	}

	return c.Status(fiber.StatusOK).JSON(models.SuccessResponse(
		fiber.StatusOK,
		"Product updated successfully",
		productInfo,
	))
}

// DeleteProduct godoc
// @Summary Delete a product
// @Description Delete a product by ID (requires authentication)
// @Tags products
// @Security BearerAuth
// @Param id path string true "Product ID (UUID)"
// @Success 200 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 404 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(
			fiber.StatusBadRequest,
			"Invalid product ID format",
		))
	}

	if err := h.service.DeleteProduct(id); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse(
			fiber.StatusNotFound,
			err.Error(),
		))
	}

	return c.Status(fiber.StatusOK).JSON(models.SuccessResponse(
		fiber.StatusOK,
		"Product deleted successfully",
		nil,
	))
}
