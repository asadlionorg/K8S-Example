package api

import (
	"strconv"

	"github.com/asadlionorg/K8S-Example/services/user_service/internal/dto"
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/services"
	"github.com/gin-gonic/gin"
)

type UserApi struct {
	userService *services.UserService
}

func NewUserApi(userService *services.UserService) *UserApi {
	return &UserApi{
		userService: userService,
	}
}

func (api *UserApi) UpdateUserApi(c *gin.Context) {
	var request dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	response, err := api.userService.UpdateUserService(c.Request.Context(), uint(id), &request)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to update user"})
		return
	}
	c.JSON(200, response)
}

func (api *UserApi) GetUserByIDApi(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := api.userService.GetUserByIDService(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}
	c.JSON(200, user)
}

func (api *UserApi) GetUserByUsernameApi(c *gin.Context) {
	username := c.Param("username")
	
	response, err := api.userService.GetUserByUsernameService(c.Request.Context(), username)
	if err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}
	c.JSON(200, response)
}
