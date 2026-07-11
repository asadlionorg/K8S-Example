package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/api"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/middlewares"
)

func RegisterAllRoutes(
	router *gin.Engine,
	AuthApi *api.AuthApi,
) {
	// ==================== 📍 API V1 BASE GROUP ====================
	apiV1 := router.Group("/api/v1")

	// ==================== 🔐 USER ROUTES ====================
	registerUserRoutes(apiV1, AuthApi)
}

func registerUserRoutes(apiV1 *gin.RouterGroup, AuthApi *api.AuthApi) {
	UserGroup := apiV1.Group("/auth")
	
	// Публичные роуты
    public := UserGroup.Group("/user")
	{
		public.POST("/register", AuthApi.RegisterUserApi)
		public.POST("/login", AuthApi.LoginUserApi)
	}
	
	// Приватные роуты(требуют авторизации)
	private := UserGroup.Group("/users")
	private.Use(middlewares.AuthMiddleware()) 
	{
		private.POST("/logout", AuthApi.LogoutUserApi)
	}
}
