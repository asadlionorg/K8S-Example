package dto

type RefreshTokenRequest struct {
    RefreshToken string `json:"refresh_token" binding:"required" example:"your_refresh_token_here"`
}

type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
