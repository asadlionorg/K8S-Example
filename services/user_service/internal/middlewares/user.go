package middlewares

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			authHeader = c.GetHeader("Users")
			log.Printf("🔄 Используем заголовок Users вместо Authorization")
		}

		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Авторизация не предоставлена"})
			c.Abort()
			return
		} 

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" || token == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Недействительный токен"})
			c.Abort()
			return
		}

		claims, err := ParseValidateToken(c.Request.Context(), token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token: " + err.Error()})
			c.Abort()
			return 
		}

		userID, err := UserIDFromClaims(claims)
		if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user_id in token"})
            c.Abort()
            return
        }

		c.Set("user_id", uint(userID))
		log.Printf("🔑 AuthMiddleware user_id: %v", userID)

        c.Next()
	}
}

func ParseValidateToken(ctx context.Context, tokenString string) (jwt.MapClaims, error) {
	secret := os.Getenv("JWT_TOKEN")
	if secret == "" {
		return nil, errors.New("JWT_SECRET not set")
	}

	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	})
	if err != nil {
		fmt.Printf("❌ [SHARED] Token validation failed: %v\n", err)
		return nil, err
	}
	if !token.Valid {
		fmt.Printf("❌ [SHARED] Token is invalid\n")
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	fmt.Printf("✅ [SHARED] Token validated successfully: user_id=%v, role=%v\n", claims["user_id"], claims["role"])

	return claims, nil
} 

func UserIDFromClaims(claims jwt.MapClaims) (uint, error) {
    // Try several common keys
    keys := []string{"user_id", "id", "sub"}

    for _, k := range keys {
        if raw, ok := claims[k]; ok && raw != nil {
            switch v := raw.(type) {
            case float64:
                if uint(v) == 0 {
                    return 0, errors.New("user_id is zero")
                }
                return uint(v), nil
            case int64:
                if uint(v) == 0 {
                    return 0, errors.New("user_id is zero")
                }
                return uint(v), nil
            case int:
                if uint(v) == 0 {
                    return 0, errors.New("user_id is zero")
                }
                return uint(v), nil
            case json.Number:
                n, err := v.Int64()
                if err != nil {
                    return 0, err
                }
                if uint(n) == 0 {
                    return 0, errors.New("user_id is zero")
                }
                return uint(n), nil
            case string:
                if strings.TrimSpace(v) == "" {
                    return 0, errors.New("user_id empty string")
                }
                parsed, err := strconv.ParseUint(v, 10, 64)
                if err != nil {
                    return 0, err
                }
                if parsed == 0 {
                    return 0, errors.New("user_id is zero")
                }
                return uint(parsed), nil
            default:
                // unsupported type — continue check other keys
            }
        }
    }

    return 0, errors.New("user_id not found or invalid in token claims")
}
