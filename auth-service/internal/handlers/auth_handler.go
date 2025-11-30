package handlers

import (
	"auth-service/internal/constants"
	"auth-service/internal/models"
	"auth-service/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService service.AuthService
	validator   *validator.Validate
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		validator:   validator.New(),
	}
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body models.RegisterRequest true "Registration details"
// @Success 201 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req models.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(fiber.StatusBadRequest, err.Error()))
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(fiber.StatusBadRequest, err.Error()))
	}

	userInfo := models.UserInfo{
		ID:       user.ID,
		Email:    user.Email,
		Name:     user.Name,
		Phone:    user.Phone,
		IsActive: user.IsActive,
	}

	return c.Status(fiber.StatusCreated).JSON(models.CreatedResponse(fiber.StatusCreated, constants.MsgUserCreated, userInfo))
}

// Login godoc
// @Summary User login
// @Description Authenticate user and return tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "Login credentials"
// @Success 200 {object} models.APIResponse{data=models.LoginResponse}
// @Failure 400 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(fiber.StatusBadRequest, err.Error()))
	}

	response, err := h.authService.Login(&req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse(fiber.StatusUnauthorized, err.Error()))
	}

	return c.JSON(models.SuccessResponse(fiber.StatusOK, constants.MsgLoginSuccessful, response))
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Get a new access token using refresh token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body models.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} models.APIResponse{data=models.RefreshTokenResponse}
// @Failure 400 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req models.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(fiber.StatusBadRequest, err.Error()))
	}

	response, err := h.authService.RefreshToken(&req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse(fiber.StatusUnauthorized, err.Error()))
	}

	return c.JSON(models.SuccessResponse(fiber.StatusOK, constants.MsgTokenRefreshed, response))
}

// ValidateToken godoc
// @Summary Validate token
// @Description Validate an access token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body models.ValidateTokenRequest true "Token to validate"
// @Success 200 {object} models.APIResponse{data=models.ValidateTokenResponse}
// @Failure 400 {object} models.APIResponse
// @Router /auth/validate [post]
func (h *AuthHandler) ValidateToken(c *fiber.Ctx) error {
	var req models.ValidateTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(fiber.StatusBadRequest, err.Error()))
	}

	response, err := h.authService.ValidateToken(req.Token)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse(fiber.StatusUnauthorized, constants.MsgInvalidToken))
	}

	return c.JSON(models.SuccessResponse(fiber.StatusOK, constants.MsgTokenValid, response))
}

// Logout godoc
// @Summary User logout
// @Description Logout user and revoke all refresh tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	if err := h.authService.Logout(userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse(fiber.StatusInternalServerError, err.Error()))
	}

	return c.JSON(models.SuccessResponse(fiber.StatusOK, constants.MsgLogoutSuccessful, nil))
}
