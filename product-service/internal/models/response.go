package models

import "github.com/google/uuid"

type APIResponse struct {
	Status  string      `json:"status"`
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type Meta struct {
	Page        int   `json:"page"`
	Limit       int   `json:"limit"`
	Total       int64 `json:"total"`
	TotalPages  int   `json:"total_pages"`
	HasNext     bool  `json:"has_next"`
	HasPrevious bool  `json:"has_previous"`
}

type ProductInfo struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	SKU         string    `json:"sku"`
	Description string    `json:"description,omitempty"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	Category    string    `json:"category,omitempty"`
	IsActive    bool      `json:"is_active"`
}

func ErrorResponse(code int, message string) APIResponse {
	status := "error"
	if code >= 200 && code < 300 {
		status = "success"
	}
	return APIResponse{
		Status:  status,
		Code:    code,
		Message: message,
		Data:    nil,
	}
}

func SuccessResponse(code int, message string, data interface{}) APIResponse {
	if message == "" {
		message = "Success"
	}
	return APIResponse{
		Status:  "success",
		Code:    code,
		Message: message,
		Data:    data,
	}
}

func PaginatedResponse(code int, message string, data interface{}, meta *Meta) APIResponse {
	if message == "" {
		message = "Success"
	}
	return APIResponse{
		Status:  "success",
		Code:    code,
		Message: message,
		Data:    data,
		Meta:    meta,
	}
}

func CreatedResponse(message string, data interface{}) APIResponse {
	if message == "" {
		message = "Resource created successfully"
	}
	return APIResponse{
		Status:  "success",
		Code:    201,
		Message: message,
		Data:    data,
	}
}
