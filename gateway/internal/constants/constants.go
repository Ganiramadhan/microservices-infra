package constants

const (
	AppName    = "API Gateway"
	AppVersion = "1.0.0"
)

const (
	MsgRateLimitExceeded           = "Rate limit exceeded"
	MsgAuthHeaderRequired          = "Authorization header required"
	MsgAuthHeaderInvalid           = "Invalid authorization header format"
	MsgTokenInvalidOrExpired       = "Invalid or expired token"
	MsgAuthenticationFailed        = "Authentication failed"
	MsgAccessDeniedUnauthorized    = "Access denied - unauthorized access"
	MsgInsufficientRolePermissions = "Access denied - insufficient role permissions"
	MsgProxyRequestFailed          = "Failed to create request"
	MsgProxyServiceUnavailable     = "Service unavailable"
	MsgProxyReadFailed             = "Failed to read response"
	MsgUserNotFoundInContext       = "User not found in context - authentication middleware must run first"
)

const (
	ResponseTypeSuccess = "success"
	ResponseTypeError   = "error"
)

const (
	HeaderAuthorization   = "Authorization"
	HeaderUserID          = "X-User-ID"
	HeaderUserEmail       = "X-User-Email"
	HeaderUserUsername    = "X-User-Username"
	HeaderUserRoles       = "X-User-Roles"
	HeaderUserPermissions = "X-User-Permissions"
	HeaderRequestID       = "X-Request-ID"
	HeaderRetryAfter      = "Retry-After"
)

// Rate Limiting
const (
	GlobalMaxRequests     = 200
	GlobalRateLimitWindow = 60 // seconds

	AuthMaxRequests      = 10 // per user/IP
	AuthRateLimitWindow  = 60 // seconds
	LoginMaxRequests     = 5  // per IP for login attempts
	LoginRateLimitWindow = 60 // 1 minute
)

const (
	AuthServiceTimeout = 10 // seconds
	ProxyTimeout       = 30 // seconds
)

var AuthSkipPaths = []string{
	"/health",
	"/api/v1/auth/",
	"/swagger/",
	"/docs/",
}

const (
	HealthStatus  = "ok"
	HealthService = "api-gateway"
)
