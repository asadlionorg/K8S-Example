package api

import (
	"log"
	"net/http"
	"strings"

	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/dto"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/middlewares"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/services"
	"github.com/gin-gonic/gin"
)

type AuthApi struct {
	AuthService *services.AuthService
}

func NewAuthApi(AuthService *services.AuthService) *AuthApi {
	return &AuthApi{
		AuthService: AuthService,
	}
}

func (api *AuthApi) RegisterUserApi(c *gin.Context) {
	var request dto.RegisterUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := api.AuthService.RegisterUserService(c.Request.Context(), &request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (api *AuthApi) LoginUserApi(c *gin.Context) {
	var request dto.LoginUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := api.AuthService.LoginUserService(c.Request.Context(), &request)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (api *AuthApi) LogoutUserApi(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Токен не предоставлен"})
        return
	} 

	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
        return
	}

	// Проверяем, что токен действителен
	claims, err := middlewares.ParseValidateToken(c.Request.Context(), tokenStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
        return
	}

	userIDFloat, ok := claims["user_id"].(float64)
    if !ok {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
        return
    }
    userID := uint(userIDFloat)

	// 🔒 ПРОВЕРЯЕМ - не в blacklist ли уже токен?
    isBlacklisted, err := api.AuthService.BlackListTokenRepo.IsTokenBlackList(c.Request.Context(), tokenStr)
    if err != nil {
        log.Printf("❌ [USER LOGOUT] Error checking blacklist: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Logout failed"})
        return
    }

    if isBlacklisted {
        log.Printf("⚠️ [USER LOGOUT] Token already blacklisted")
        c.JSON(http.StatusOK, gin.H{"message": "Вы уже вышли из системы"})
        return
    }

    // АТОМАРНАЯ ОПЕРАЦИЯ
    if err := api.AuthService.LogoutService(c.Request.Context(), userID, tokenStr); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to logout"})
        return
    }

    log.Printf("✅ [USER LOGOUT] Successfully logged out user ID=%d", userID)
    
    response := dto.UserLogoutResponse{
		Message: "Выход из аккаунта",
	}
	
    c.JSON(http.StatusOK, response)
}
