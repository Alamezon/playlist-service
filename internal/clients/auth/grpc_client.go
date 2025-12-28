package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	authv1 "github.com/Alamezon/playlist-service/gen/auth/v1"
	"github.com/Alamezon/playlist-service/internal/clients/grpcutil"
	"google.golang.org/grpc"
)

type GRPCClient struct {
	conn    *grpc.ClientConn
	client  authv1.AuthServiceClient
	timeout time.Duration
}

// Если у тебя в проекте принято закрывать соединение — оставляем conn внутри клиента.
func NewGRPCClient(ctx context.Context, addr string, timeout time.Duration) (*GRPCClient, error) {
	conn, err := grpcutil.DialInsecure(ctx, addr)
	if err != nil {
		return nil, err
	}

	return &GRPCClient{
		conn:    conn,
		client:  authv1.NewAuthServiceClient(conn),
		timeout: timeout,
	}, nil
}

func (c *GRPCClient) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

// Validate реализует auth.Client и используется interceptor’ом.
func (c *GRPCClient) Validate(ctx context.Context, token string) (string, error) {
	token = strings.TrimSpace(token)
	token = strings.TrimPrefix(token, "Bearer ")
	token = strings.TrimSpace(token)

	req := &authv1.ValidateTokenRequest{Token: token}

	callCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.client.ValidateToken(callCtx, req)
	if err != nil {
		return "", err
	}

	userID := strings.TrimSpace(resp.GetUserId())
	if userID == "" {
		return "", fmt.Errorf("auth: empty user_id from ValidateToken")
	}
	return userID, nil
}

// (необязательно, но удобно) compile-time проверка интерфейса
var _ Client = (*GRPCClient)(nil)
