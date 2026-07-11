package grpc

import (
	"context"

	userpb "github.com/asadlionorg/K8S-Example/protobuf"
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/dto"
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/services"
)

type UserServer struct {
	userpb.UnimplementedUserServiceServer
	userService *services.UserService
}

func NewUserServer(userService *services.UserService) *UserServer {
    return &UserServer{
        userService: userService,
    }
}

func (server *UserServer) RegisterUser(
	ctx context.Context,
	request *userpb.RegisterUserRequest,
) (
	*userpb.RegisterUserResponse,
	error,
) {
	dtoRequest := dto.CreateUserRequest{
		Username: request.GetUsername(),
		Password: request.GetPassword(),
	}

	result, err := server.userService.RegisterUserService(ctx, &dtoRequest)
	if err != nil {
		return nil, err
	}

	return &userpb.RegisterUserResponse{
		Id: int64(result.ID),
		Username: result.Username,
	}, nil
}

func (server *UserServer) LoginUser(
	ctx context.Context,
	request *userpb.LoginUserRequest,
) (
	*userpb.LoginUserResponse, 
	error,
) {
	dtoRequest := &dto.UserLoginRequest{
		Username: request.GetUsername(),
		Password: request.GetPassword(),
	}

	result, err := server.userService.LoginUserService(ctx, dtoRequest)
	if err != nil {
		return nil, err
	}

	return &userpb.LoginUserResponse{
		User: &userpb.UserResponse{
            Id:          int64(result.ID),
            Username:    result.Username,
		},
	}, nil
}
