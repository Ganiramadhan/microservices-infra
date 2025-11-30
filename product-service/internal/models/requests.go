package models

type CreateProductRequest struct {
	Name        string  `json:"name" validate:"required,min=3,max=200"`
	Description string  `json:"description"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	Stock       int     `json:"stock" validate:"gte=0"`
	SKU         string  `json:"sku" validate:"required,min=3,max=100"`
	Category    string  `json:"category" validate:"required,min=2,max=100"`
	CreatedBy   string  `json:"created_by"`
}

type UpdateProductRequest struct {
	Name        string  `json:"name" validate:"omitempty,min=3,max=200"`
	Description string  `json:"description"`
	Price       float64 `json:"price" validate:"omitempty,gt=0"`
	Stock       int     `json:"stock" validate:"omitempty,gte=0"`
	Category    string  `json:"category" validate:"omitempty,min=2,max=100"`
	IsActive    *bool   `json:"is_active"`
}
