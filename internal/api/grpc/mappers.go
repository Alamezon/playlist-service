package grpcapi

import (
	"github.com/Alamezon/playlist-service/gen/playlist/v1"
	"github.com/Alamezon/playlist-service/internal/domain"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toProtoPlaylist(p *domain.Playlist) *playlistv1.Playlist {
	if p == nil {
		return nil
	}

	return &playlistv1.Playlist{
		Id:          p.ID,
		OwnerUserId: p.OwnerUserID,
		Title:       p.Title,
		Description: p.Description,
		IsPublic:    p.IsPublic,
		LikeCount:   p.LikeCount,
		CreatedAt:   timestamppb.New(p.CreatedAt),
		UpdatedAt:   timestamppb.New(p.UpdatedAt),
		// Tracks НЕ заполняем здесь — они грузятся отдельным запросом.
	}
}

func toProtoTrack(t domain.PlaylistTrack) *playlistv1.PlaylistTrack {
	return &playlistv1.PlaylistTrack{
		TrackId:  t.TrackID,
		Position: int32(t.Position),
		AddedAt:  timestamppb.New(t.AddedAt),
	}
}

func toProtoPlaylistWithTracks(p *domain.Playlist, tracks []domain.PlaylistTrack) *playlistv1.Playlist {
	out := toProtoPlaylist(p)
	if out == nil {
		return nil
	}

	if len(tracks) == 0 {
		out.Tracks = []*playlistv1.PlaylistTrack{}
		return out
	}

	out.Tracks = make([]*playlistv1.PlaylistTrack, 0, len(tracks))
	for _, t := range tracks {
		out.Tracks = append(out.Tracks, toProtoTrack(t))
	}
	return out
}
