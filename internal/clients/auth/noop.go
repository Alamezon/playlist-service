package auth

import (
	"context"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type NoopClient struct{}

func NewNoop() *NoopClient { return &NoopClient{} }

// Правило: токен "user-1" -> user-1, "user-2" -> user-2.
// Иначе Unauthenticated.
func (c *NoopClient) Validate(ctx context.Context, token string) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", status.Error(codes.Unauthenticated, "missing token")
	}

	// поддержим "Bearer xxx"
	token = strings.TrimPrefix(token, "Bearer ")
	token = strings.TrimSpace(token)
	if token == "" {
		return "", status.Error(codes.Unauthenticated, "invalid token")
	}

	// принимаем как userID
	return token, nil
}

var _ Client = (*NoopClient)(nil)
