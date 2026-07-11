package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/clients"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/dto"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/repositories"
	"github.com/asadlionorg/K8S-Example/services/auth_service/internal/utils"
	"github.com/redis/go-redis/v9"
)

type AuthService struct {
	TokenRepo repositories.TokenRepository
	BlackListTokenRepo repositories.BlackListTokenRepository

	UserClient *clients.UserClient

	RedisClient *redis.Client
}

func NewAuthService(
	tokenRepo repositories.TokenRepository,
	blackListTokenRepo repositories.BlackListTokenRepository,
	userClient *clients.UserClient,
	redisClient *redis.Client,
) *AuthService {
	return &AuthService{
		TokenRepo:          tokenRepo,
		BlackListTokenRepo: blackListTokenRepo,
		UserClient:         userClient,
		RedisClient:        redisClient,
	}
}

func (s *AuthService) RegisterUserService(ctx context.Context, request *dto.RegisterUserRequest) (*dto.RegisterUserResponse, error) {
	if request.Username == "" {
		return nil, fmt.Errorf("Введите - Username")
	}
	if request.Password == "" {
		return nil, fmt.Errorf("Введите - Пароль")
	}

	newUser, err := s.UserClient.RegisterUser(ctx, request.Username, request.Password)
	if err != nil {
		return nil, fmt.Errorf("Регистрация не прошла: %w", err.Error())
	}

	return &dto.RegisterUserResponse{
		ID: uint(newUser.Id),
		Username: newUser.Username,
		Message: "Успешная регистрация",
	}, nil
}

func (s *AuthService) LoginUserService(ctx context.Context, request *dto.LoginUserRequest) (*dto.LoginResponse, error) {
	if request.Username == "" {
		return nil, fmt.Errorf("Введите - Username")
	}
	if request.Password == "" {
		return nil, fmt.Errorf("Введите - Пароль")
	}

	user, err := s.UserClient.LoginUser(ctx, request.Username, request.Password)
	if err != nil {
		return nil, fmt.Errorf("неверные учётные данные")
	}

	// Генерация токенов
	accessToken, err := utils.GenerateToken(uint(user.GetUser().Id), time.Hour)
	if err != nil {
		return nil, fmt.Errorf("Ошибка при генерации access токена")
	}
	refreshToken, err := utils.GenerateToken(uint(user.GetUser().Id), 24*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("Ошибка при генерации refresh токена")
	}

	// Сохраняем refresh в Redis/Repo
	if err := s.TokenRepo.SetToken(
		ctx,
		uint(user.GetUser().Id),
		accessToken,
		refreshToken,
		time.Hour,
		7*24*time.Hour,
	); err != nil {
		return nil, fmt.Errorf("Ошибка при сохранении токенов")
	}

	return &dto.LoginResponse{
		ID: uint(user.User.Id),
		Username: user.User.Username,
		Message: "Вход в систему",
		AccessToken: accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) LogoutService(ctx context.Context, userID uint, token string) error {
	var wg sync.WaitGroup
	var errs []error
	var mu sync.Mutex

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.TokenRepo.DeleteToken(ctx, userID); err != nil {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := s.BlackListTokenRepo.SetBlackListToken(ctx, userID, token); err != nil {
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
		}
	}()
	wg.Wait()
	if len(errs) > 0 {
		return fmt.Errorf("logout failed: %v", errs)
	}
	return nil
}
