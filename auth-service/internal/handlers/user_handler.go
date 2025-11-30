package handlers

import (
	"auth-service/internal/constants"
	"auth-service/internal/models"
	"auth-service/internal/service"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	userService service.UserService
	validator   *validator.Validate
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
		validator:   validator.New(),
	}
}

// GetProfile godoc
// @Summary Get user profile
// @Description Get current user profile
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.APIResponse{data=models.UserInfo}
// @Failure 401 {object} models.APIResponse
// @Failure 404 {object} models.APIResponse
// @Router /users/profile [get]
func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse(fiber.StatusNotFound, constants.MsgUserNotFound))
	}

	return c.JSON(models.SuccessResponse(fiber.StatusOK, constants.MsgProfileRetrieved, user))
}

// GetUserByID godoc
// @Summary Get user by ID
// @Description Get user information by ID (admin only)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} models.APIResponse{data=models.UserInfo}
// @Failure 400 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 404 {object} models.APIResponse
// @Router /users/{id} [get]
func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	id := c.Params("id")

	user, err := h.userService.GetUserByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse(fiber.StatusNotFound, constants.MsgUserNotFound))
	}

	return c.JSON(models.SuccessResponse(fiber.StatusOK, constants.MsgUserRetrieved, user))
}

// GetUsers godoc
// @Summary Get users list
// @Description Get paginated list of users (admin only)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} models.APIResponse{data=models.UserListResponse}
// @Failure 401 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /users [get]
func (h *UserHandler) GetUsers(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	response, total, err := h.userService.GetUsers(page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse(fiber.StatusInternalServerError, err.Error()))
	}

	// Calculate pagination metadata
	totalPages := int(total) / limit
	if int(total)%limit > 0 {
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

	return c.JSON(models.PaginatedResponse(fiber.StatusOK, constants.MsgUsersRetrieved, response, meta))
}

// UpdateProfile godoc
// @Summary Update user profile
// @Description Update current user profile
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.UpdateUserRequest true "Update details"
// @Success 200 {object} models.APIResponse{data=models.UserInfo}
// @Failure 400 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /users/profile [put]
func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(fiber.StatusBadRequest, err.Error()))
	}

	user, err := h.userService.UpdateUser(userID, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse(fiber.StatusInternalServerError, err.Error()))
	}

	return c.JSON(models.SuccessResponse(fiber.StatusOK, constants.MsgProfileUpdated, user))
}

// UpdateUser godoc
// @Summary Update user
// @Description Update user information by ID (admin only)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Param request body models.UpdateUserRequest true "Update details"
// @Success 200 {object} models.APIResponse{data=models.UserInfo}
// @Failure 400 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(fiber.StatusBadRequest, err.Error()))
	}

	user, err := h.userService.UpdateUser(id, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse(fiber.StatusInternalServerError, err.Error()))
	}

	return c.JSON(models.SuccessResponse(fiber.StatusOK, constants.MsgUserUpdated, user))
}

// ChangePassword godoc
// @Summary Change password
// @Description Change current user password
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.ChangePasswordRequest true "Password change details"
// @Success 200 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /users/change-password [post]
func (h *UserHandler) ChangePassword(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	var req models.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(fiber.StatusBadRequest, err.Error()))
	}

	if err := h.userService.ChangePassword(userID, &req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(fiber.StatusBadRequest, err.Error()))
	}

	return c.JSON(models.SuccessResponse(fiber.StatusOK, constants.MsgPasswordChanged, nil))
}

// UpdateUserStatus godoc
// @Summary Update user status
// @Description Update user active status (admin only)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Param request body models.UpdateUserStatusRequest true "Status update details"
// @Success 200 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /users/{id}/status [patch]
func (h *UserHandler) UpdateUserStatus(c *fiber.Ctx) error {
	id := c.Params("id")

	var req models.UpdateUserStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse(fiber.StatusBadRequest, err.Error()))
	}

	if err := h.userService.UpdateUserStatus(id, &req); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse(fiber.StatusInternalServerError, err.Error()))
	}

	return c.JSON(models.SuccessResponse(fiber.StatusOK, constants.MsgUserUpdated, nil))
}

// DeleteUser godoc
// @Summary Delete user
// @Description Delete user by ID (admin only)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} models.APIResponse
// @Failure 400 {object} models.APIResponse
// @Failure 401 {object} models.APIResponse
// @Failure 500 {object} models.APIResponse
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.userService.DeleteUser(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse(fiber.StatusInternalServerError, err.Error()))
	}

	return c.JSON(models.SuccessResponse(fiber.StatusOK, constants.MsgUserDeleted, nil))
}
