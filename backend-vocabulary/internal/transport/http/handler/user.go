package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	domain "github.com/shodruzhoshimzoda/vocabulary/internal/domain/user"
	service "github.com/shodruzhoshimzoda/vocabulary/internal/service/user"
)



type AuthHandler struct {
	authService *service.AuthService
}


func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}


func (h *AuthHandler) SignUp(ctx *gin.Context) {

	var req domain.SignUpDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	userUUID, err := h.authService.SignUp(ctx.Request.Context(), req)
	if err != nil {
		if errors.Is(err, domain.ErrUserAlreadyExists) {
			ctx.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register user", "description": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"uuid": userUUID})
}



func (h *AuthHandler) SignIn(ctx *gin.Context) {
	var req domain.SignInDTO
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "description": err.Error()})
		return
	}

	user, err := h.authService.SignIn(ctx.Request.Context(), req)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidEmailOrPassword) {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password", "description": err.Error()})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sign in", "description": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, user)
}