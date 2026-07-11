package services

import (
	"context"
	"fmt"
	"time"


	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/middlewares"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/repositories"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/utils"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/dto"
)

type TokenService struct {
	tokenRepo repositories.TokenRepository
	blackListTokenRepo repositories.BlackListTokenRepository
}

func NewTokenService(
	tokenRepo repositories.TokenRepository,
	blackListTokenRepo repositories.BlackListTokenRepository,
) *TokenService {
	return &TokenService{
		tokenRepo: tokenRepo,
		blackListTokenRepo: blackListTokenRepo,
	}
}

func (s *TokenService) RefreshTokenService(ctx context.Context, request *dto.RefreshTokenRequest) (*dto.RefreshTokenResponse, error) {
	if request.RefreshToken == "" {
		return nil, fmt.Errorf("refresh token - обьязателен.")
	}

	// 1. Проверяем черный список
	isBlackListToken, err := s.blackListTokenRepo.IsTokenBlackList(ctx, request.RefreshToken)
	if err != nil {
        return nil, fmt.Errorf("ошибка проверки токена: %w", err)
    }
    if isBlackListToken {
        return nil, fmt.Errorf("токен недействителен")
    }

	// 2. Валидируем refresh token
	claims, err := middlewares.ParseValidateToken(ctx, request.RefreshToken)
	if err != nil {
		return nil, err
	}

	// 3. Извлекаем user_id
	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return nil, fmt.Errorf("неверный формат user_id в токене")
	}
	userID := uint(userIDFloat)

	// 4. УДАЛЯЕМ старые токены пользователя (важно!)
	if err := s.tokenRepo.DeleteToken(ctx, userID); err != nil {
		// Логируем, но продолжаем
        fmt.Printf("Warning: failed to delete old tokens for user %d: %v\n", userID, err)
	}

	// 5. Старый refresh token в черный список
	if err := s.blackListTokenRepo.SetBlackListToken(ctx, userID, request.RefreshToken); err != nil {
        return nil, fmt.Errorf("ошибка блокировки старого токена: %w", err)
    }

	// 6. Генерируем новые токены
	accessToken, err := utils.GenerateToken(userID, 15*time.Minute)
	if err != nil {
		return nil, err
	}
	refreshToken, err := utils.GenerateToken(userID, 7*24*time.Hour)
	if err != nil {
		return nil, err
	}

	// 7. Сохраняем новые
	if err := s.tokenRepo.SetToken(
		ctx,
		userID,
		accessToken,
		refreshToken,
		15*time.Minute,
        7*24*time.Hour,
	); err != nil {
        return nil, fmt.Errorf("ошибка сохранения токенов: %w", err)
    }

	return &dto.RefreshTokenResponse{
		AccessToken: accessToken,
		RefreshToken: refreshToken,
	}, nil
}

