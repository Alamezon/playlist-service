package auth

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func IsUnauthenticated(err error) bool {
	if err == nil {
		return false
	}
	st, ok := status.FromError(err)
	if ok && st.Code() == codes.Unauthenticated {
		return true
	}
	// на всякий: если где-то заворачиваем в errors.Join/Wrap
	var s interface{ GRPCStatus() *status.Status }
	if errors.As(err, &s) && s.GRPCStatus() != nil && s.GRPCStatus().Code() == codes.Unauthenticated {
		return true
	}
	return false
}
