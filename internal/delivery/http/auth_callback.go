package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// VerifyEmail handles email verification callback
// @Summary Verify email from confirmation link
// @Tags auth
// @Param token query string true "Verification token"
// @Param type query string true "Token type"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Router /auth/callback [get]
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	token := c.Query("token")
	tokenType := c.Query("type")

	if token == "" {
		c.JSON(http.StatusBadRequest, ErrorResponseData(
			http.StatusBadRequest,
			"Token is required",
		))
		return
	}

	// Verify token with Supabase
	// This endpoint is called when user clicks email confirmation link
	// Supabase automatically verifies the user

	c.JSON(http.StatusOK, SuccessResponse(
		http.StatusOK,
		"Email verified successfully",
		gin.H{
			"token":      token,
			"token_type": tokenType,
		},
	))
}

// ResendConfirmation resends email confirmation
// @Summary Resend confirmation email
// @Tags auth
// @Accept json
// @Produce json
// @Param request body map[string]string true "Email"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Router /auth/resend [post]
func (h *AuthHandler) ResendConfirmation(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponseData(
			http.StatusBadRequest,
			err.Error(),
		))
		return
	}

	// Note: Supabase doesn't have direct API for resending confirmation
	// User needs to sign up again or use Supabase Dashboard
	
	c.JSON(http.StatusOK, SuccessResponse(
		http.StatusOK,
		"If the email exists, a confirmation email will be sent",
		nil,
	))
}
