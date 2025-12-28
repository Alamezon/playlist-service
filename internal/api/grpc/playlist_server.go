package grpcapi

import (
	"context"

	playlistv1 "github.com/Alamezon/playlist-service/gen/playlist/v1"
	"github.com/Alamezon/playlist-service/internal/authctx"
	"github.com/Alamezon/playlist-service/internal/clients/auth"
	playlistsvc "github.com/Alamezon/playlist-service/internal/service/playlist"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// PlaylistServer — вызывает слой service.
type PlaylistServer struct {
	playlistv1.UnimplementedPlaylistServiceServer

	auth        auth.Client
	playlistSvc playlistsvc.Service
}

func NewPlaylistServer(authClient auth.Client, plSvc playlistsvc.Service) *PlaylistServer {
	return &PlaylistServer{
		auth:        authClient,
		playlistSvc: plSvc,
	}
}

func (s *PlaylistServer) CreatePlaylist(ctx context.Context, req *playlistv1.CreatePlaylistRequest) (*playlistv1.Playlist, error) {
	userID := authctx.UserIDFromContext(ctx)

	p, err := s.playlistSvc.Create(ctx, userID, req.GetTitle(), req.GetDescription(), req.GetIsPublic())
	if err != nil {
		return nil, toStatusError(err)
	}
	return toProtoPlaylist(p), nil
}

const defaultTracksLimit = 1000

func (s *PlaylistServer) GetPlaylist(ctx context.Context, req *playlistv1.GetPlaylistRequest) (*playlistv1.Playlist, error) {
	userID := authctx.UserIDFromContext(ctx)

	p, err := s.playlistSvc.Get(ctx, userID, req.GetPlaylistId())
	if err != nil {
		return nil, toStatusError(err)
	}

	if !req.GetIncludeTracks() {
		return toProtoPlaylist(p), nil
	}

	tracks, err := s.playlistSvc.ListTracks(ctx, userID, req.GetPlaylistId(), defaultTracksLimit, 0)
	if err != nil {
		return nil, toStatusError(err)
	}

	return toProtoPlaylistWithTracks(p, tracks), nil
}

func (s *PlaylistServer) AddTrack(ctx context.Context, req *playlistv1.AddTrackRequest) (*emptypb.Empty, error) {
	userID := authctx.UserIDFromContext(ctx)

	// proto: uint32 position
	// правило: position=0 -> append (в repo это position=-1)
	pos := int(req.GetPosition())
	if pos == 0 {
		pos = -1
	}

	if err := s.playlistSvc.AddTrack(ctx, userID, req.GetPlaylistId(), req.GetTrackId(), pos); err != nil {
		return nil, toStatusError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *PlaylistServer) RemoveTrack(ctx context.Context, req *playlistv1.RemoveTrackRequest) (*emptypb.Empty, error) {
	userID := authctx.UserIDFromContext(ctx)

	if err := s.playlistSvc.RemoveTrack(ctx, userID, req.GetPlaylistId(), req.GetTrackId()); err != nil {
		return nil, toStatusError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *PlaylistServer) UpdatePlaylist(ctx context.Context, req *playlistv1.UpdatePlaylistRequest) (*playlistv1.Playlist, error) {
	userID := authctx.UserIDFromContext(ctx)

	patch := playlistsvc.UpdatePatch{
		PlaylistID: req.GetPlaylistId(),
	}

	// oneof: проверяем, какое поле реально передали
	if v, ok := req.TitleUpdate.(*playlistv1.UpdatePlaylistRequest_Title); ok {
		patch.Title = &v.Title
	}
	if v, ok := req.DescriptionUpdate.(*playlistv1.UpdatePlaylistRequest_Description); ok {
		patch.Description = &v.Description
	}
	if v, ok := req.PublicUpdate.(*playlistv1.UpdatePlaylistRequest_IsPublic); ok {
		patch.IsPublic = &v.IsPublic
	}

	// если вообще ничего не передали — ошибка
	if patch.Title == nil && patch.Description == nil && patch.IsPublic == nil {
		return nil, status.Error(codes.InvalidArgument, "no fields to update")
	}

	p, err := s.playlistSvc.Update(ctx, userID, patch)
	if err != nil {
		return nil, toStatusError(err)
	}
	return toProtoPlaylist(p), nil
}

func (s *PlaylistServer) DeletePlaylist(ctx context.Context, req *playlistv1.DeletePlaylistRequest) (*emptypb.Empty, error) {
	userID := authctx.UserIDFromContext(ctx)

	if err := s.playlistSvc.Delete(ctx, userID, req.GetPlaylistId()); err != nil {
		return nil, toStatusError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *PlaylistServer) LikePlaylist(ctx context.Context, req *playlistv1.LikePlaylistRequest) (*playlistv1.LikePlaylistResponse, error) {
	return nil, status.Error(codes.Unimplemented, "LikePlaylist not implemented yet")
}

func (s *PlaylistServer) SearchPlaylists(ctx context.Context, req *playlistv1.SearchPlaylistsRequest) (*playlistv1.SearchPlaylistsResponse, error) {
	userID := authctx.UserIDFromContext(ctx)

	pls, next, err := s.playlistSvc.Search(ctx, userID, playlistsvc.SearchRequest{
		Query:       req.GetQuery(),
		OnlyPublic:  req.GetOnlyPublic(),
		OwnerUserID: req.GetOwnerUserId(),
		Limit:       req.GetLimit(),
		Offset:      req.GetOffset(),
	})
	if err != nil {
		return nil, toStatusError(err)
	}

	out := make([]*playlistv1.Playlist, 0, len(pls))
	for _, p := range pls {
		out = append(out, toProtoPlaylist(p))
	}

	return &playlistv1.SearchPlaylistsResponse{
		Playlists:  out,
		NextOffset: next,
	}, nil
}
