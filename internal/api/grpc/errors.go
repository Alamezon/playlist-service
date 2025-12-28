package grpcapi

import (
	"errors"

	"github.com/Alamezon/playlist-service/internal/repository"
	playlistsvc "github.com/Alamezon/playlist-service/internal/service/playlist"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toStatusError(err error) error {
	if err == nil {
		return nil
	}

	// Валидация (400)
	if errors.Is(err, playlistsvc.ErrValidation) {
		return status.Error(codes.InvalidArgument, err.Error())
	}

	if errors.Is(err, playlistsvc.ErrForbidden) {
    return status.Error(codes.PermissionDenied, "forbidden")
	}
	
	// Репозиторий
	if errors.Is(err, repository.ErrNotFound) {
		return status.Error(codes.NotFound, "not found")
	}
	if errors.Is(err, repository.ErrConflict) {
		return status.Error(codes.AlreadyExists, "conflict")
	}

	if errors.Is(err, playlistsvc.ErrSearchUnavailable) {
		return status.Error(codes.Unavailable, "search unavailable")
	}

	// Остальное
	return status.Error(codes.Internal, err.Error())
}
