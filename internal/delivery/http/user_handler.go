package http

import (
	"errors"
	"net/http"

	"github.com/belvatd/first-go/internal/domain"
	"github.com/belvatd/first-go/internal/usecase"
	"github.com/gin-gonic/gin"
)

// UserHandler handles HTTP requests for user operations
type UserHandler struct {
	userUsecase usecase.UserUsecase
}

// NewUserHandler creates a new user handler
func NewUserHandler(userUsecase usecase.UserUsecase) *UserHandler {
	return &UserHandler{
		userUsecase: userUsecase,
	}
}

// CreateUser handles POST /users
// @Summary Create a new user
// @Tags users
// @Accept json
// @Produce json
// @Param request body domain.CreateUserRequest true "Create User Request"
// @Success 201 {object} domain.User
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req domain.CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponseData(http.StatusBadRequest, err.Error()))
		return
	}

	user, err := h.userUsecase.CreateUser(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, SuccessResponse(
		http.StatusCreated,
		"User created successfully",
		user,
	))
}

// GetUser handles GET /users/:id
// @Summary Get a user by ID
// @Tags users
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} domain.User
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")

	user, err := h.userUsecase.GetUser(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, SuccessResponse(
		http.StatusOK,
		"User retrieved successfully",
		user,
	))
}

// ListUsers handles GET /users
// @Summary List all users
// @Tags users
// @Produce json
// @Success 200 {array} domain.User
// @Failure 500 {object} ErrorResponse
// @Router /users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	users, err := h.userUsecase.ListUsers(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, SuccessResponse(
		http.StatusOK,
		"Users retrieved successfully",
		users,
	))
}

// UpdateUser handles PUT /users/:id
// @Summary Update a user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param request body domain.UpdateUserRequest true "Update User Request"
// @Success 200 {object} domain.User
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var req domain.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponseData(http.StatusBadRequest, err.Error()))
		return
	}

	user, err := h.userUsecase.UpdateUser(c.Request.Context(), id, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, SuccessResponse(
		http.StatusOK,
		"User updated successfully",
		user,
	))
}

// DeleteUser handles DELETE /users/:id
// @Summary Delete a user
// @Tags users
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} SuccessResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")

	err := h.userUsecase.DeleteUser(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, SuccessResponse(
		http.StatusOK,
		"User deleted successfully",
		nil,
	))
}

// handleError handles errors and returns appropriate HTTP status codes
func (h *UserHandler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, ErrorResponseData(http.StatusNotFound, "Resource not found"))
	case errors.Is(err, domain.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, ErrorResponseData(http.StatusBadRequest, err.Error()))
	case errors.Is(err, domain.ErrConflict):
		c.JSON(http.StatusConflict, ErrorResponseData(http.StatusConflict, err.Error()))
	default:
		// Log actual error for debugging
		c.JSON(http.StatusInternalServerError, ErrorResponseData(http.StatusInternalServerError, "Internal server error: "+err.Error()))
	}
}
