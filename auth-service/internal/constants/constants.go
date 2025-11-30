package constants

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

// Auth Messages
const (
	MsgLoginSuccessful    = "Login successful"
	MsgLogoutSuccessful   = "Logout successful"
	MsgRegisterSuccess    = "Registration successful"
	MsgTokenRefreshed     = "Token refreshed successfully"
	MsgTokenValid         = "Token is valid"
	MsgInvalidCredentials = "Invalid credentials"
	MsgUserNotFound       = "User not found"
	MsgUserAlreadyExists  = "User already exists"
	MsgEmailAlreadyExists = "Email already exists"
	MsgInvalidToken       = "Invalid token"
	MsgTokenExpired       = "Token expired"
	MsgPasswordChanged    = "Password changed successfully"
	MsgPasswordMismatch   = "Password mismatch"
	MsgInvalidUUIDFormat  = "Invalid UUID format"
)

// User Messages
const (
	MsgUserCreated       = "User created successfully"
	MsgUserUpdated       = "User updated successfully"
	MsgUserDeleted       = "User deleted successfully"
	MsgUserRetrieved     = "User retrieved successfully"
	MsgUsersRetrieved    = "Users retrieved successfully"
	MsgUserStatusUpdated = "User status updated successfully"
	MsgProfileRetrieved  = "Profile retrieved successfully"
	MsgProfileUpdated    = "Profile updated successfully"
)

// Validation Messages
const (
	MsgInvalidEmail    = "Invalid email format"
	MsgInvalidPassword = "Password must be at least 6 characters"
	MsgRequiredField   = "This field is required"
)

// Pagination
const (
	DefaultPage     = 1
	DefaultPageSize = 10
	MaxPageSize     = 100
)

// Token Types
const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

// User Status
const (
	UserStatusActive   = true
	UserStatusInactive = false
)

// HTTP Headers
const (
	HeaderAuthorization = "Authorization"
	HeaderContentType   = "Content-Type"
	HeaderRequestID     = "X-Request-ID"
)

// Service Names
const (
	ServiceNameAuth = "auth-service"
)
