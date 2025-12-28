package repository

import (
	"context"

	"github.com/Alamezon/playlist-service/internal/domain"
)

type PlaylistSearchParams struct {
	Query       string
	RequesterID string

	OnlyPublic  bool
	OwnerUserID string

	Limit  uint32
	Offset uint32
}

// PlaylistRepository — CRUD плейлистов.
type PlaylistRepository interface {
	Create(ctx context.Context, p *domain.Playlist) (*domain.Playlist, error)
	GetByID(ctx context.Context, id string) (*domain.Playlist, error)
	Update(ctx context.Context, p *domain.Playlist) (*domain.Playlist, error)
	Delete(ctx context.Context, id string) error
	Search(ctx context.Context, params PlaylistSearchParams) ([]*domain.Playlist, error)
}

// PlaylistTracksRepository — операции с треками в плейлисте.
type PlaylistTracksRepository interface {
	AddTrack(ctx context.Context, playlistID string, trackID string, position int) error
	RemoveTrack(ctx context.Context, playlistID string, trackID string) error
	// ListTracks можно добавить на этапе 5, но можно заложить уже сейчас:
	ListTracks(ctx context.Context, playlistID string, limit, offset int) ([]domain.PlaylistTrack, error)
}

// PlaylistLikesRepository — лайки.
type PlaylistLikesRepository interface {
	Like(ctx context.Context, playlistID string, userID string) error
	Unlike(ctx context.Context, playlistID string, userID string) error
}

