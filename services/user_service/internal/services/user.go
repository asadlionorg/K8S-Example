package services

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/asadlionorg/K8S-Example/services/user_service/internal/dto"
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/models"
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/repositories"
)

type UserService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

func (s *UserService) UpdateUserService(ctx context.Context, id uint, request *dto.UpdateUserRequest) (*dto.UserResponse, error) {
	updates := make(map[string]interface{})

	if request.Username != nil || *request.Username != "" {
		updates["username"] = *request.Username
	}

	if len(updates) == 0 {
		return nil, errors.New("Нет данных для обновления")
	}
	
	if err := s.userRepo.UpdateUser(ctx, id, updates); err != nil {
		return nil, err
	}

	updatedUser, err := s.userRepo.GetUserByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить обновленного пользователя: %w", err)
	}

	return dto.FromUserModel(updatedUser), nil
}


func (s *UserService) GetUserByIDService(ctx context.Context, id uint) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return dto.FromUserModel(user), nil
}
	
func (s *UserService) GetUserByUsernameService(ctx context.Context, username string) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	return dto.FromUserModel(user), nil
}

func (s *UserService) RegisterUserService(ctx context.Context, request *dto.CreateUserRequest) (*dto.UserResponse, error) {
	userData := &models.User{
		Username: request.Username,
	}
	if err := userData.HashPassword(request.Password); err != nil {
		log.Printf("❌ Ошибка хеширования пароля: %v", err)
		return nil, err
	}
	if err := s.userRepo.CreateUser(ctx, userData); err != nil {
		return nil, err
	}

    return dto.FromUserModel(userData), nil
}

func (s *UserService) LoginUserService(ctx context.Context, request *dto.UserLoginRequest) (*dto.UserResponse, error) {
	user, err := s.userRepo.GetUserByUsername(ctx, request.Username)
	if err != nil {
		return nil, err
	}

	if user.Password == "" {
		return nil, errors.New("Пароль обьязателен")
	}

	if !user.CheckPassword(request.Password) {
		return nil, errors.New("invalid password")
	}
	return dto.FromUserModel(user), nil
}
