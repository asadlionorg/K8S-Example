package grpc

import (
	"fmt"
	"net"

	userpb "github.com/asadlionorg/K8S-Example/protobuf"
	"github.com/asadlionorg/K8S-Example/services/user_service/internal/services"
	"google.golang.org/grpc"
)

func StartGRPCServer(userService *services.UserService, port string) error {
	grpcServer := grpc.NewServer()
	userpb.RegisterUserServiceServer(grpcServer, NewUserServer(userService))

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}

	return grpcServer.Serve(lis)
}
