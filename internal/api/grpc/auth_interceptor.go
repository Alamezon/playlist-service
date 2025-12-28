package grpcapi

import (
	"context"
	"strings"

	"github.com/Alamezon/playlist-service/internal/authctx"
	"github.com/Alamezon/playlist-service/internal/clients/auth"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type AuthInterceptor struct {
	authClient auth.Client

	allowDevUserID bool
}

func NewAuthInterceptor(authClient auth.Client, allowDevUserID bool) *AuthInterceptor {
	return &AuthInterceptor{authClient: authClient, allowDevUserID: allowDevUserID}
}

func (i *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {

		if isPublicMethod(info.FullMethod) {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}

		// 1) token
		token := ""
		if vals := md.Get("authorization"); len(vals) > 0 {
			token = strings.TrimSpace(vals[0])
		}
		if token == "" && i.allowDevUserID {
			// dev fallback: x-user-id
			if vals := md.Get("x-user-id"); len(vals) > 0 {
				userID := strings.TrimSpace(vals[0])
				if userID != "" {
					ctx = authctx.WithUserID(ctx, userID)
					return handler(ctx, req)
				}
			}
		}
		if token == "" {
			return nil, status.Error(codes.Unauthenticated, "missing authorization")
		}

		// 2) validate token via auth service
		userID, err := i.authClient.Validate(ctx, token)
		if err != nil {
			// важно различать "невалиден" и "сервис упал"
			if auth.IsUnauthenticated(err) {
				return nil, status.Error(codes.Unauthenticated, "invalid authorization")
			}
			return nil, status.Error(codes.Unavailable, "auth unavailable")
		}

		ctx = authctx.WithUserID(ctx, userID)
		return handler(ctx, req)
	}
}

// Разрешённые без auth методы
func isPublicMethod(fullMethod string) bool {
	switch fullMethod {
	case "/grpc.health.v1.Health/Check",
		"/grpc.health.v1.Health/Watch":
		return true
	default:
		// reflection endpoints:
		return strings.HasPrefix(fullMethod, "/grpc.reflection.v1alpha.ServerReflection/")
	}
}
