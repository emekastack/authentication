package handlers

import (
	"net/http"

	"github.com/emeka/authentication/dto"
	"github.com/emeka/authentication/middleware"
	"github.com/emeka/authentication/repository"
	"github.com/emeka/authentication/services"
	"github.com/emeka/authentication/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	authService services.AuthService
	userRepo    repository.UserRepository
}

func NewAuthHandler(authService services.AuthService, userRepo repository.UserRepository) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userRepo:    userRepo,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondBadRequest(c, err.Error())
		return
	}

	response, err := h.authService.Register(&req)
	if err != nil {
		if err == repository.ErrEmailExists {
			utils.RespondBadRequest(c, "Email already exists")
			return
		}
		utils.RespondInternalError(c, "Error creating user")
		return
	}

	utils.RespondJSON(c, http.StatusCreated, response)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondBadRequest(c, err.Error())
		return
	}

	response, err := h.authService.Login(&req)
	if err != nil {
		if err == services.ErrInvalidCredentials {
			utils.RespondUnauthorized(c, "Invalid email or password")
			return
		}
		utils.RespondInternalError(c, "Error logging in")
		return
	}

	utils.RespondJSON(c, http.StatusOK, response)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondBadRequest(c, err.Error())
		return
	}

	accessToken, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		utils.RespondUnauthorized(c, "Invalid or expired refresh token")
		return
	}

	utils.RespondJSON(c, http.StatusOK, dto.RefreshResponse{
		AccessToken: accessToken,
	})
}

func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	// Get user claims from context (set by auth middleware)
	claimsValue, exists := c.Get(middleware.UserContextKey)
	if !exists {
		utils.RespondUnauthorized(c, "User not found in context")
		return
	}

	claims, ok := claimsValue.(*services.Claims)
	if !ok {
		utils.RespondInternalError(c, "Invalid claims type")
		return
	}

	// Get full user details from database
	user, err := h.userRepo.FindByID(claims.UserID)
	if err != nil {
		if err == repository.ErrUserNotFound {
			utils.RespondNotFound(c, "User not found")
			return
		}
		utils.RespondInternalError(c, "Error fetching user")
		return
	}

	utils.RespondJSON(c, http.StatusOK, user.ToResponse())
}

// Helper function to get user ID from context
func GetUserIDFromContext(c *gin.Context) (uuid.UUID, error) {
	claimsValue, exists := c.Get(middleware.UserContextKey)
	if !exists {
		return uuid.Nil, services.ErrInvalidToken
	}

	claims, ok := claimsValue.(*services.Claims)
	if !ok {
		return uuid.Nil, services.ErrInvalidToken
	}

	return claims.UserID, nil
}
