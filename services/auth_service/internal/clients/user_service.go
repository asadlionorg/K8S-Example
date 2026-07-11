package clients

import (
	"context"
	"log"

	userpb "github.com/asadlionorg/K8S-Example/protobuf"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UserClient struct {
	userClient userpb.UserServiceClient
	conn *grpc.ClientConn
}

func NewUserClient(addr string) (*UserClient, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	userClient := userpb.NewUserServiceClient(conn)

	return &UserClient{
		userClient: userClient,
		conn: conn,
	}, nil
}

// END CONNECT gRPC ------------------

func (c *UserClient) RegisterUser(ctx context.Context, username, password string) (*userpb.RegisterUserResponse, error) {
	resp, err := c.userClient.RegisterUser(ctx, &userpb.RegisterUserRequest{
		Username: username,
		Password: password,
	})

	if err != nil {
		log.Printf("gRPC LoginUser error: %v", err)
        return nil, err
	}
	return resp, nil
} 

func (c *UserClient) LoginUser(ctx context.Context, username, password string) (*userpb.LoginUserResponse, error) {
	resp, err := c.userClient.LoginUser(ctx, &userpb.LoginUserRequest{
		Username: username,
		Password: password,
	})

	if err != nil {
		log.Printf("gRPC LoginUser error: %v", err)
        return nil, err
	}
	return resp, nil
}

func (c *UserClient) Close() {
    if c.conn != nil {
        c.conn.Close()
    }
}
