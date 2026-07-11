package routes

import (
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/api"
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterAllRoutes(
	router *gin.Engine,
	userApi *api.UserApi,
) {
	// ==================== 📍 API V1 BASE GROUP ====================
	apiV1 := router.Group("/api/v1")
	
	// ==================== 👥 USER ROUTES ====================
	registerUserRoutes(apiV1, userApi)
}

// ==================== 👥 USER ROUTES ====================
func registerUserRoutes(apiV1 *gin.RouterGroup, userApi *api.UserApi) {
	// 🔐 PRIVATE ROUTES - USER access required
	private := apiV1.Group("/users")
	private.Use(middlewares.AuthMiddleware())
	{
		private.PATCH("/user-update/:id", userApi.UpdateUserApi)
		private.GET("/user/id/:id", userApi.GetUserByIDApi)
		private.GET("/user/username/:username", userApi.GetUserByUsernameApi)
	}
}
