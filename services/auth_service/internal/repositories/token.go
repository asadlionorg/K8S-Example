package repositories

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/models"
)

type TokenRepository interface {
	SetToken(ctx context.Context, userID uint, accessToken, refreshToken string, ttlAccess, ttlRefresh time.Duration) error
	GetToken(ctx context.Context, userID uint) (*models.Token, error)
	DeleteToken(ctx context.Context, userID uint) error
}

type TokenRepo struct {
	rdb *redis.Client
}

func NewTokenRepository(rdb *redis.Client) TokenRepository {
	return &TokenRepo{
		rdb: rdb,
	}
}

// Формируем ключ для Redis
func makeTokenKey(userID uint) string {
	return fmt.Sprintf("auth:token:%d", userID)
}

func (r *TokenRepo) SetToken(ctx context.Context, userID uint, accessToken, refreshToken string, ttlAccess, ttlRefresh time.Duration) error {
	key := makeTokenKey(userID)
	data := map[string]interface{}{
		"user_id": userID,
		"access_token": accessToken,
		"refresh_token": refreshToken,
		"created_at":    time.Now().Unix(),
	}

	// Сохраняем оба токена
	if err := r.rdb.HSet(ctx, key, data).Err(); err != nil {
		return err
	}

	// Устанавливаем TTL на минимальное значение
	return r.rdb.Expire(ctx, key, ttlRefresh).Err()
}

func (r *TokenRepo) GetToken(ctx context.Context, userID uint) (*models.Token, error) {
	key := makeTokenKey(userID)
	result, err := r.rdb.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, err
	}
    if len(result) == 0 {
        return nil, fmt.Errorf("token not found")
    }

	return &models.Token{
		AccessToken:  result["access_token"],
		RefreshToken: result["refresh_token"],
	}, nil
}

func (r *TokenRepo) DeleteToken(ctx context.Context, userID uint) error {
	key := makeTokenKey(userID)
	return r.rdb.Del(ctx, key).Err()
}


// --------------------------------------------------------------------------
// Черный список токенов

type BlackListTokenRepository interface {
    SetBlackListToken(ctx context.Context, userID uint, token string) error
    IsTokenBlackList(ctx context.Context, token string) (bool, error)
    GetBlackListToken(ctx context.Context, token string) (*models.BlackListToken, error)
    DeleteBlackListToken(ctx context.Context, token string) error
}

// Реализация репозитория
type BlackListTokenRepo struct {
	rdb *redis.Client
}

// Конструктор
func NewBlackListTokenRepository(rdb *redis.Client) *BlackListTokenRepo {
	return &BlackListTokenRepo{
		rdb: rdb,
	}
}

// Формируем ключ для Redis
func makeBlacklistedTokenKey(token string) string {
    return fmt.Sprintf("auth:blacklisted_token:%s", token)
}

func (r *BlackListTokenRepo) SetBlackListToken(ctx context.Context, userID uint, token string) error {
    tokenBlackListed := &models.BlackListToken{
        UserID:    userID,
        Token:     token,
        CreatedAt: time.Now(),
        ExpiresAt: time.Now().Add(24 * time.Hour),
    }

    key := makeBlacklistedTokenKey(tokenBlackListed.Token)
    data := map[string]interface{}{
        "user_id":    strconv.FormatUint(uint64(userID), 10),
        "token":      tokenBlackListed.Token,
        "created_at": tokenBlackListed.CreatedAt.Unix(),
        "expires_at": tokenBlackListed.ExpiresAt.Unix(),
    }
    ttl := time.Until(tokenBlackListed.ExpiresAt)
    if err := r.rdb.HSet(ctx, key, data).Err(); err != nil {
        return err
    }
    return r.rdb.Expire(ctx, key, ttl).Err()
}

func (r *BlackListTokenRepo) IsTokenBlackList(ctx context.Context, token string) (bool, error) {
    key := makeBlacklistedTokenKey(token)
    exists, err := r.rdb.Exists(ctx, key).Result()
    if err != nil {
        return false, err
    }
    return exists > 0, nil
}

func (r *BlackListTokenRepo) GetBlackListToken(ctx context.Context, token string) (*models.BlackListToken, error) {
    key := makeBlacklistedTokenKey(token)
    result, err := r.rdb.HGetAll(ctx, key).Result()
    if err != nil {
        return nil, err
    }
    if len(result) == 0 {
        return nil, fmt.Errorf("blacklisted token not found")
    }
    createdAtUnix, _ := ParseInt64(result["created_at"], 10, 64)
    expiresAtUnix, _ := ParseInt64(result["expires_at"], 10, 64)
    userID, _ := ParseInt64(result["user_id"], 10, 64)
    return &models.BlackListToken{
        UserID:    uint(userID),
        Token:     result["token"],
        CreatedAt: time.Unix(createdAtUnix, 0),
        ExpiresAt: time.Unix(expiresAtUnix, 0),
    }, nil
}

func (r *BlackListTokenRepo) DeleteBlackListToken(ctx context.Context, token string) error {
    key := makeBlacklistedTokenKey(token)
    return r.rdb.Del(ctx, key).Err()
}

// Вспомогательная функция для парсинга int64
func ParseInt64(s string, base int, bitSize int) (int64, error) {
	return strconv.ParseInt(s, base, bitSize)
}
