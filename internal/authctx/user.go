package authctx

import (
	"context"
	"strings"

	"google.golang.org/grpc/metadata"
)

const (
	HeaderUserID = "x-user-id"
	DefaultUser  = "noop-user"
)

type ctxKeyUserID struct{}

func WithUserID(ctx context.Context, userID string) context.Context {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		userID = DefaultUser
	}
	return context.WithValue(ctx, ctxKeyUserID{}, userID)
}

func UserIDFromContext(ctx context.Context) string {
	// 1) приоритет: user_id, который положил interceptor
	if v := ctx.Value(ctxKeyUserID{}); v != nil {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}

	// 2) fallback для dev: metadata x-user-id
	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		vals := md.Get(HeaderUserID)
		if len(vals) > 0 {
			u := strings.TrimSpace(vals[0])
			if u != "" {
				return u
			}
		}
	}

	// 3) дефолт
	return DefaultUser
}
