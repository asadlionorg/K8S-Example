package dto

import "github.com/asadlionorg/K8S-Example/services/user_service/internal/models"

type UpdateUserRequest struct {
	Username *string `json:"username"`
}

type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

func FromUserModel(user *models.User) *UserResponse {
    if user == nil {
		return nil
	}

	return &UserResponse{
		ID:       user.ID,
		Username: user.Username,
	}
}

type CreateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}