package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"microservice/internal/modules/auth/dto"
	"microservice/internal/modules/auth/service"
	"microservice/pkg/response"
)

// AuthController handles authentication-related HTTP requests
type AuthController struct {
	authService service.AuthService
	validator   *validator.Validate
}

// NewController creates a new AuthController
func NewController(authService service.AuthService) *AuthController {
	return &AuthController{
		authService: authService,
		validator:   validator.New(),
	}
}

// Login godoc
// @Summary      Authenticate user with AD/LDAP
// @Description  Login user and return JWT tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginRequest true "Login credentials"
// @Success      200  {object}  response.Response{data=dto.TokenResponse}
// @Failure      400  {object}  response.Response
// @Failure      401  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /auth/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request body", "INVALID_INPUT")
		return
	}

	// Validate request
	if err := c.validator.Struct(req); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		return
	}

	// Call service to authenticate user
	tokenResponse, userInfo, err := c.authService.Login(&req)
	if err != nil {
		response.Error(ctx, http.StatusUnauthorized, "Authentication failed: "+err.Error(), "AUTH_FAILED")
		return
	}

	// Return success response with tokens and user info
	response.Success(ctx, http.StatusOK, gin.H{
		"tokens": tokenResponse,
		"user":   userInfo,
	})
}

// RefreshToken godoc
// @Summary      Refresh access token
// @Description  Generate new access token using refresh token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body dto.RefreshTokenRequest true "Refresh token"
// @Success      200  {object}  response.Response{data=dto.TokenResponse}
// @Failure      400  {object}  response.Response
// @Failure      401  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /auth/refresh [post]
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid request body", "INVALID_INPUT")
		return
	}

	// Validate request
	if err := c.validator.Struct(req); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		return
	}

	// Call service to refresh token
	tokenResponse, err := c.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		response.Error(ctx, http.StatusUnauthorized, "Token refresh failed: "+err.Error(), "REFRESH_FAILED")
		return
	}

	// Return success response with new tokens
	response.Success(ctx, http.StatusOK, tokenResponse)
}

// GetProfile godoc
// @Summary      Get user profile
// @Description  Get authenticated user profile information
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response{data=dto.UserInfo}
// @Failure      401  {object}  response.Response
// @Failure      500  {object}  response.Response
// @Router       /auth/profile [get]
func (c *AuthController) GetProfile(ctx *gin.Context) {
	// Get user from context (set by JWT middleware)
	userClaims, exists := ctx.Get("user")
	if !exists {
		response.Error(ctx, http.StatusUnauthorized, "Unauthorized", "UNAUTHORIZED")
		return
	}

	// Extract user info from claims
	user, ok := userClaims.(map[string]interface{})
	if !ok {
		response.Error(ctx, http.StatusInternalServerError, "Failed to parse user claims", "INTERNAL_ERROR")
		return
	}

	// Convert groups interface{} array to string array
	var groups []string
	if groupsInterface, ok := user["groups"].([]interface{}); ok {
		for _, g := range groupsInterface {
			if gs, ok := g.(string); ok {
				groups = append(groups, gs)
			}
		}
	}

	// Create user info object
	userInfo := dto.UserInfo{
		Username: user["username"].(string),
		Email:    user["email"].(string),
		Groups:   groups,
	}

	// Set FullName if available
	if fullName, ok := user["fullName"].(string); ok {
		userInfo.FullName = fullName
	} else {
		userInfo.FullName = userInfo.Username
	}

	response.Success(ctx, http.StatusOK, userInfo)
}
