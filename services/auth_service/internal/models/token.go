package models

import "time"

type Token struct {
	UserID       uint      `json:"user_id"`
	AccessToken  string    `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	CreatedAt    time.Time `json:"created_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type BlackListToken struct {
    Token     string    `json:"token"`
    UserID    uint      `json:"user_id"`
    CreatedAt time.Time `json:"created_at"`
    ExpiresAt time.Time `json:"expires_at"`
}
