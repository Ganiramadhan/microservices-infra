package constants

// Service Info
const (
	ServiceNameProduct = "product-service"
	ServiceVersion     = "1.0.0"
)

// Default Values
const (
	DefaultPort     = "8002"
	DefaultGRPCPort = "9002"
	DefaultPage     = 1
	DefaultPageSize = 10
	MaxPageSize     = 100
)

// HTTP Status Messages
const (
	MsgSuccess          = "Success"
	MsgCreated          = "Resource created successfully"
	MsgUpdated          = "Resource updated successfully"
	MsgDeleted          = "Resource deleted successfully"
	MsgBadRequest       = "Invalid request"
	MsgUnauthorized     = "Unauthorized"
	MsgForbidden        = "Forbidden"
	MsgNotFound         = "Resource not found"
	MsgInternalError    = "Internal server error"
	MsgValidationFailed = "Validation failed"
)

// Product Messages
const (
	MsgProductCreated          = "Product created successfully"
	MsgProductUpdated          = "Product updated successfully"
	MsgProductDeleted          = "Product deleted successfully"
	MsgProductRetrieved        = "Product retrieved successfully"
	MsgProductsRetrieved       = "Products retrieved successfully"
	MsgProductNotFound         = "Product not found"
	MsgProductSKUAlreadyExists = "Product with this SKU already exists"
	MsgInvalidProductID        = "Invalid product ID"
	MsgInvalidRequestBody      = "Invalid request body"
)

// Auth Messages
const (
	MsgAuthHeaderRequired = "Authorization header is required"
	MsgInvalidAuthHeader  = "Invalid authorization header format. Expected: Bearer <token>"
	MsgInvalidToken       = "Invalid or expired token"
)

// HTTP Headers
const (
	HeaderAuthorization = "Authorization"
	HeaderContentType   = "Content-Type"
	HeaderRequestID     = "X-Request-ID"
	HeaderUserAgent     = "User-Agent"
)

// Log Levels
const (
	LogLevelInfo  = "INFO"
	LogLevelWarn  = "WARN"
	LogLevelError = "ERROR"
	LogLevelDebug = "DEBUG"
)

// Health Status
const (
	StatusOK      = "ok"
	StatusHealthy = "healthy"
)
