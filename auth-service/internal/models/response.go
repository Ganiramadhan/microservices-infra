package models

import "github.com/google/uuid"

// APIResponse is the standardized response wrapper
type APIResponse struct {
	Status  string      `json:"status"`  // "success" or "error"
	Code    int         `json:"code"`    // HTTP status code
	Message string      `json:"message"` // Human-readable message
	Data    interface{} `json:"data"`    // Response data (can be null)
	Meta    *Meta       `json:"meta,omitempty"`
}

// Meta contains pagination metadata
type Meta struct {
	Page        int   `json:"page"`
	Limit       int   `json:"limit"`
	Total       int64 `json:"total"`
	TotalPages  int   `json:"total_pages"`
	HasNext     bool  `json:"has_next"`
	HasPrevious bool  `json:"has_previous"`
}

type LoginResponse struct {
	User         *UserInfo `json:"user"`
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int       `json:"expires_in"` // in seconds
}

type RefreshTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"` // in seconds
}

type ValidateTokenResponse struct {
	Valid  bool      `json:"valid"`
	UserID uuid.UUID `json:"user_id,omitempty"`
	User   *UserInfo `json:"user,omitempty"`
}

type UserInfo struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone,omitempty"`
	IsActive  bool      `json:"is_active"`
	CreatedAt string    `json:"created_at,omitempty"`
	UpdatedAt string    `json:"updated_at,omitempty"`
}

type UserListResponse struct {
	Users []UserInfo `json:"users"`
}

// Helper functions for creating standardized responses

// ErrorResponse creates an error response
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

// SuccessResponse creates a success response without pagination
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

// PaginatedResponse creates a success response with pagination metadata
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

// CreatedResponse creates a 201 Created response
func CreatedResponse(code int, message string, data interface{}) APIResponse {
	if message == "" {
		message = "Resource created successfully"
	}
	return APIResponse{
		Status:  "success",
		Code:    code,
		Message: message,
		Data:    data,
	}
}
