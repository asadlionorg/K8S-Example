package dto

type RegisterUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterUserResponse struct {
	ID 		 	 uint   `json:"id"`
	Username 	 string `json:"username"`
	Message      string `json:"message"`
}

type LoginResponse struct {
	ID           uint   `json:"id"`
	Username     string `json:"username"`
	Message      string `json:"message"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type UserLogoutResponse struct {
	Message string `json:"message"`
}
