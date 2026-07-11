package utils

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userID uint, duration time.Duration) (string, error) {
	secret := os.Getenv("JWT_TOKEN")
	if secret == "" {
		return "", errors.New("JWT_TOKEN - не указан в переменных окружения")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"iat": time.Now().Unix(), 
		"exp": time.Now().Add(duration).Unix(),
	})
	return token.SignedString([]byte(secret))
}
