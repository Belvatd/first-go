package http

import (
	"net/http"

	"github.com/belvatd/first-go/internal/domain"
	"github.com/belvatd/first-go/internal/usecase"
	"github.com/belvatd/first-go/pkg/supabase"
	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication operations
type AuthHandler struct {
	supabaseClient *supabase.Client
	userUsecase    usecase.UserUsecase
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(supabaseClient *supabase.Client, userUsecase usecase.UserUsecase) *AuthHandler {
	return &AuthHandler{
		supabaseClient: supabaseClient,
		userUsecase:    userUsecase,
	}
}

// SignUpRequest represents the signup request payload
type SignUpRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// LoginRequest represents the login request payload
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse represents the authentication response
type AuthResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token,omitempty"`
	User         interface{} `json:"user"`
	ExpiresIn    int         `json:"expires_in,omitempty"`
}

// SignUp handles user registration
// @Summary Sign up a new user
// @Tags auth
// @Accept json
// @Produce json
// @Param request body SignUpRequest true "Sign Up Request"
// @Success 201 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/signup [post]
func (h *AuthHandler) SignUp(c *gin.Context) {
	var req SignUpRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponseData(http.StatusBadRequest, err.Error()))
		return
	}

	// Sign up using Supabase Auth (creates user in auth.users)
	authResp, err := h.supabaseClient.SignUp(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponseData(
			http.StatusBadRequest,
			"Failed to sign up: "+err.Error(),
		))
		return
	}

	// authResp.User is a struct, not interface
	authID := authResp.User.ID

	// Create user profile in public.users table
	user, err := h.userUsecase.CreateUser(c.Request.Context(), &domain.CreateUserRequest{
		AuthID: authID,
		Email:  req.Email,
		Name:   req.Email, // Default name to email, user can update later
	})
	if err != nil {
		// Log error but don't fail the signup
		// User is already created in auth.users
		c.JSON(http.StatusCreated, APIResponse{
			StatusCode: http.StatusCreated,
			Message:    "User created in auth but profile creation failed. Please contact support.",
			Data: gin.H{
				"access_token":  authResp.AccessToken,
				"refresh_token": authResp.RefreshToken,
				"user":          authResp.User,
				"expires_in":    authResp.ExpiresIn,
			},
			Error: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, SuccessResponse(
		http.StatusCreated,
		"User registered successfully",
		gin.H{
			"access_token":  authResp.AccessToken,
			"refresh_token": authResp.RefreshToken,
			"user":          user,
			"expires_in":    authResp.ExpiresIn,
		},
	))
}

// Login handles user authentication
// @Summary Login with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login Request"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponseData(http.StatusBadRequest, err.Error()))
		return
	}

	// Sign in using Supabase Auth
	authResp, err := h.supabaseClient.SignIn(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		// Log detailed error for debugging
		c.JSON(http.StatusUnauthorized, ErrorResponseData(
			http.StatusUnauthorized,
			err.Error(), // Show actual error from Supabase
		))
		return
	}

	// Get user profile from public.users
	user, err := h.userUsecase.GetUserByAuthID(c.Request.Context(), authResp.User.ID)
	if err != nil {
		// If profile not found, return auth user data
		c.JSON(http.StatusOK, SuccessResponse(
			http.StatusOK,
			"Login successful (profile not found)",
			gin.H{
				"access_token":  authResp.AccessToken,
				"refresh_token": authResp.RefreshToken,
				"user":          authResp.User,
				"expires_in":    authResp.ExpiresIn,
			},
		))
		return
	}

	c.JSON(http.StatusOK, SuccessResponse(
		http.StatusOK,
		"Login successful",
		gin.H{
			"access_token":  authResp.AccessToken,
			"refresh_token": authResp.RefreshToken,
			"user":          user,
			"expires_in":    authResp.ExpiresIn,
		},
	))
}

// Logout handles user logout
// @Summary Logout current user
// @Tags auth
// @Security BearerAuth
// @Produce json
// @Success 200 {object} SuccessResponse
// @Failure 401 {object} ErrorResponse
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	// Get token from context (set by auth middleware)
	token, exists := c.Get("auth_token")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponseData(
			http.StatusUnauthorized,
			"Not authenticated",
		))
		return
	}

	// Sign out using Supabase Auth
	err := h.supabaseClient.SignOut(c.Request.Context(), token.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponseData(
			http.StatusInternalServerError,
			"Failed to logout",
		))
		return
	}

	c.JSON(http.StatusOK, SuccessResponse(
		http.StatusOK,
		"Logged out successfully",
		nil,
	))
}

// RefreshTokenRequest represents the refresh token request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshToken handles token refresh
// @Summary Refresh access token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RefreshTokenRequest true "Refresh Token Request"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponseData(http.StatusBadRequest, err.Error()))
		return
	}

	// Refresh token using Supabase Auth
	authResp, err := h.supabaseClient.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, ErrorResponseData(
			http.StatusUnauthorized,
			"Invalid refresh token",
		))
		return
	}

	c.JSON(http.StatusOK, SuccessResponse(
		http.StatusOK,
		"Token refreshed successfully",
		gin.H{
			"access_token":  authResp.AccessToken,
			"refresh_token": authResp.RefreshToken,
			"user":          authResp.User,
			"expires_in":    authResp.ExpiresIn,
		},
	))
}

// GetProfile handles getting current user profile
// @Summary Get current user profile
// @Tags auth
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Router /auth/profile [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := GetAuthenticatedUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponseData(
			http.StatusUnauthorized,
			"Not authenticated",
		))
		return
	}

	// Get user from public.users table by auth_id
	user, err := h.userUsecase.GetUserByAuthID(c.Request.Context(), userID)
	if err != nil {
		// If user not found in public.users, return basic auth data
		email, _ := GetAuthenticatedUserEmail(c)
		c.JSON(http.StatusOK, SuccessResponse(
			http.StatusOK,
			"Profile not found. Please complete your profile.",
			gin.H{
				"auth_id": userID,
				"email":   email,
			},
		))
		return
	}

	c.JSON(http.StatusOK, SuccessResponse(
		http.StatusOK,
		"Profile retrieved successfully",
		user,
	))
}
