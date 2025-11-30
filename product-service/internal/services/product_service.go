package service

import (
	"errors"
	"product-service/internal/models"
	"product-service/internal/repository"
	"product-service/pkg/broker"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProductService interface {
	CreateProduct(req *models.CreateProductRequest) (*models.Product, error)
	GetProductByID(id uuid.UUID) (*models.Product, error)
	GetProducts(page, limit int, category string) ([]models.Product, int64, error)
	UpdateProduct(id uuid.UUID, req *models.UpdateProductRequest) (*models.Product, error)
	DeleteProduct(id uuid.UUID) error
}

type productService struct {
	repo     repository.ProductRepository
	rabbitMQ *broker.RabbitMQ
}

func NewProductService(repo repository.ProductRepository, rabbitMQ *broker.RabbitMQ) ProductService {
	return &productService{
		repo:     repo,
		rabbitMQ: rabbitMQ,
	}
}

func (s *productService) CreateProduct(req *models.CreateProductRequest) (*models.Product, error) {
	existingProduct, err := s.repo.FindBySKU(req.SKU)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existingProduct != nil {
		return nil, errors.New("product with this SKU already exists")
	}

	// Parse CreatedBy UUID
	createdByUUID, err := uuid.Parse(req.CreatedBy)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		SKU:         req.SKU,
		Category:    req.Category,
		IsActive:    true,
		CreatedBy:   createdByUUID,
	}

	if err := s.repo.Create(product); err != nil {
		return nil, err
	}

	// Publish event to RabbitMQ
	go s.rabbitMQ.PublishProductCreated(map[string]interface{}{
		"product_id": product.ID,
		"name":       product.Name,
		"sku":        product.SKU,
		"price":      product.Price,
		"timestamp":  time.Now(),
	})

	return product, nil
}

func (s *productService) GetProductByID(id uuid.UUID) (*models.Product, error) {
	product, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}
	return product, nil
}

func (s *productService) GetProducts(page, limit int, category string) ([]models.Product, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	products, total, err := s.repo.FindAll(page, limit, category)
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (s *productService) UpdateProduct(id uuid.UUID, req *models.UpdateProductRequest) (*models.Product, error) {
	product, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Stock >= 0 {
		product.Stock = req.Stock
	}
	if req.Category != "" {
		product.Category = req.Category
	}
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}

	if err := s.repo.Update(product); err != nil {
		return nil, err
	}

	// Publish event to RabbitMQ
	go s.rabbitMQ.PublishProductUpdated(map[string]interface{}{
		"product_id": product.ID,
		"name":       product.Name,
		"sku":        product.SKU,
		"price":      product.Price,
		"is_active":  product.IsActive,
		"timestamp":  time.Now(),
	})

	return product, nil
}

func (s *productService) DeleteProduct(id uuid.UUID) error {
	product, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("product not found")
		}
		return err
	}

	if err := s.repo.Delete(id); err != nil {
		return err
	}

	// Publish event to RabbitMQ
	go s.rabbitMQ.PublishProductDeleted(product.ID)

	return nil
}
