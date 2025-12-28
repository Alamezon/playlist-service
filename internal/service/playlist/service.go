package playlist

import (
	"context"
	"errors"
	"strings"

	"github.com/Alamezon/playlist-service/internal/domain"
	"github.com/Alamezon/playlist-service/internal/repository"
	"github.com/Alamezon/playlist-service/internal/clients/search"
)

var (
    ErrValidation       = errors.New("validation error")
    ErrForbidden        = errors.New("forbidden")
    ErrSearchUnavailable = errors.New("search unavailable")
)


type Service interface {
	Create(ctx context.Context, ownerUserID, title, description string, isPublic bool) (*domain.Playlist, error)
	Get(ctx context.Context, requesterUserID, playlistID string) (*domain.Playlist, error)
	Update(ctx context.Context, requesterUserID string, patch UpdatePatch) (*domain.Playlist, error)
	Delete(ctx context.Context, requesterUserID, playlistID string) error
	AddTrack(ctx context.Context, requesterUserID, playlistID, trackID string, position int) error
	RemoveTrack(ctx context.Context, requesterUserID, playlistID, trackID string) error
	ListTracks(ctx context.Context, requesterUserID, playlistID string, limit, offset int) ([]domain.PlaylistTrack, error)
	Search(ctx context.Context, requesterUserID string, req SearchRequest) ([]*domain.Playlist, uint32, error)
}

type UpdatePatch struct {
	PlaylistID string

	Title       *string
	Description *string
	IsPublic    *bool
}

type service struct {
	playlists repository.PlaylistRepository
	tracks    repository.PlaylistTracksRepository
	search              search.Client
	validateTracks       bool
	validateTracksStrict bool

}

type SearchRequest struct {
	Query       string
	OnlyPublic  bool
	OwnerUserID string
	Limit       uint32
	Offset      uint32
}

func New(playlists repository.PlaylistRepository, tracks repository.PlaylistTracksRepository, searchClient search.Client, validateTracks, validateTracksStrict bool) Service {
	return &service{
		playlists:            playlists,
		tracks:               tracks,
		search:               searchClient,
		validateTracks:       validateTracks,
		validateTracksStrict: validateTracksStrict,
	}
}



func (s *service) Create(ctx context.Context, ownerUserID, title, description string, isPublic bool) (*domain.Playlist, error) {
	ownerUserID = strings.TrimSpace(ownerUserID)
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)

	if ownerUserID == "" {
		return nil, errors.Join(ErrValidation, errors.New("owner_user_id is required"))
	}
	if title == "" {
		return nil, errors.Join(ErrValidation, errors.New("title is required"))
	}
	if len(title) > 200 {
		return nil, errors.Join(ErrValidation, errors.New("title is too long (max 200)"))
	}
	if len(description) > 2000 {
		return nil, errors.Join(ErrValidation, errors.New("description is too long (max 2000)"))
	}

	return s.playlists.Create(ctx, &domain.Playlist{
		OwnerUserID: ownerUserID,
		Title:       title,
		Description: description,
		IsPublic:    isPublic,
	})
}

func (s *service) Get(ctx context.Context, requesterUserID, playlistID string) (*domain.Playlist, error) {
	requesterUserID = strings.TrimSpace(requesterUserID)
	playlistID = strings.TrimSpace(playlistID)

	if playlistID == "" {
		return nil, errors.Join(ErrValidation, errors.New("playlist_id is required"))
	}
	if requesterUserID == "" {
		// у нас временно всегда есть noop-user, но на всякий случай
		return nil, errors.Join(ErrValidation, errors.New("requester_user_id is required"))
	}

	p, err := s.playlists.GetByID(ctx, playlistID)
	if err != nil {
		return nil, err
	}

	// Доступ: публичный — всем; приватный — только владельцу
	if !p.IsPublic && p.OwnerUserID != requesterUserID {
		return nil, ErrForbidden
	}

	return p, nil
}


func (s *service) Update(ctx context.Context, requesterUserID string, patch UpdatePatch) (*domain.Playlist, error) {
	requesterUserID = strings.TrimSpace(requesterUserID)
	if requesterUserID == "" {
		return nil, errors.Join(ErrValidation, errors.New("requester_user_id is required"))
	}
	patch.PlaylistID = strings.TrimSpace(patch.PlaylistID)
	if patch.PlaylistID == "" {
		return nil, errors.Join(ErrValidation, errors.New("playlist_id is required"))
	}

	current, err := s.playlists.GetByID(ctx, patch.PlaylistID)
	if err != nil {
		return nil, err
	}
	if current.OwnerUserID != requesterUserID {
		return nil, ErrForbidden
	}

	updated := *current

	if patch.Title != nil {
		t := strings.TrimSpace(*patch.Title)
		if t == "" {
			return nil, errors.Join(ErrValidation, errors.New("title is required"))
		}
		if len(t) > 200 {
			return nil, errors.Join(ErrValidation, errors.New("title is too long (max 200)"))
		}
		updated.Title = t
	}

	if patch.Description != nil {
		d := strings.TrimSpace(*patch.Description)
		if len(d) > 2000 {
			return nil, errors.Join(ErrValidation, errors.New("description is too long (max 2000)"))
		}
		updated.Description = d
	}

	if patch.IsPublic != nil {
		updated.IsPublic = *patch.IsPublic
	}

	return s.playlists.Update(ctx, &updated)
}


func (s *service) Delete(ctx context.Context, requesterUserID, playlistID string) error {
	requesterUserID = strings.TrimSpace(requesterUserID)
	playlistID = strings.TrimSpace(playlistID)

	if requesterUserID == "" {
		return errors.Join(ErrValidation, errors.New("requester_user_id is required"))
	}
	if playlistID == "" {
		return errors.Join(ErrValidation, errors.New("playlist_id is required"))
	}

	p, err := s.playlists.GetByID(ctx, playlistID)
	if err != nil {
		return err
	}
	if p.OwnerUserID != requesterUserID {
		return ErrForbidden
	}

	return s.playlists.Delete(ctx, playlistID)
}

func (s *service) AddTrack(ctx context.Context, requesterUserID, playlistID, trackID string, position int) error {
	requesterUserID = strings.TrimSpace(requesterUserID)
	playlistID = strings.TrimSpace(playlistID)
	trackID = strings.TrimSpace(trackID)

	if requesterUserID == "" {
		return errors.Join(ErrValidation, errors.New("requester_user_id is required"))
	}
	if playlistID == "" {
		return errors.Join(ErrValidation, errors.New("playlist_id is required"))
	}
	if trackID == "" {
		return errors.Join(ErrValidation, errors.New("track_id is required"))
	}

		if s.validateTracks && s.search != nil {
		exists, err := s.search.TrackExists(ctx, trackID)
		if err != nil {
			if s.validateTracksStrict {
				return ErrSearchUnavailable
			}
			// soft mode: игнорируем недоступность
		} else if !exists {
			return errors.Join(ErrValidation, errors.New("unknown track_id"))
		}
	}

	// Только владелец может менять состав плейлиста
	p, err := s.playlists.GetByID(ctx, playlistID)
	if err != nil {
		return err
	}
	if p.OwnerUserID != requesterUserID {
		return ErrForbidden
	}

	if position == 0 {
		position = -1
	}
	
	return s.tracks.AddTrack(ctx, playlistID, trackID, position)
}

func (s *service) RemoveTrack(ctx context.Context, requesterUserID, playlistID, trackID string) error {
	requesterUserID = strings.TrimSpace(requesterUserID)
	playlistID = strings.TrimSpace(playlistID)
	trackID = strings.TrimSpace(trackID)

	if requesterUserID == "" {
		return errors.Join(ErrValidation, errors.New("requester_user_id is required"))
	}
	if playlistID == "" {
		return errors.Join(ErrValidation, errors.New("playlist_id is required"))
	}
	if trackID == "" {
		return errors.Join(ErrValidation, errors.New("track_id is required"))
	}

	p, err := s.playlists.GetByID(ctx, playlistID)
	if err != nil {
		return err
	}
	if p.OwnerUserID != requesterUserID {
		return ErrForbidden
	}

	return s.tracks.RemoveTrack(ctx, playlistID, trackID)
}

func (s *service) ListTracks(ctx context.Context, requesterUserID, playlistID string, limit, offset int) ([]domain.PlaylistTrack, error) {
	requesterUserID = strings.TrimSpace(requesterUserID)
	playlistID = strings.TrimSpace(playlistID)

	if playlistID == "" {
		return nil, errors.Join(ErrValidation, errors.New("playlist_id is required"))
	}
	if requesterUserID == "" {
		return nil, errors.Join(ErrValidation, errors.New("requester_user_id is required"))
	}

	p, err := s.playlists.GetByID(ctx, playlistID)
	if err != nil {
		return nil, err
	}

	// Право на просмотр треков:
	// public — всем, private — только owner
	if !p.IsPublic && p.OwnerUserID != requesterUserID {
		return nil, ErrForbidden
	}

	return s.tracks.ListTracks(ctx, playlistID, limit, offset)
}

func (s *service) Search(ctx context.Context, requesterUserID string, req SearchRequest) ([]*domain.Playlist, uint32, error) {
	requesterUserID = strings.TrimSpace(requesterUserID)
	if requesterUserID == "" {
		return nil, 0, errors.Join(ErrValidation, errors.New("requester_user_id is required"))
	}

	owner := strings.TrimSpace(req.OwnerUserID)
	if owner != "" && owner != requesterUserID {
		return nil, 0, ErrForbidden
	}

	limit := req.Limit
	if limit == 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	params := repository.PlaylistSearchParams{
		Query:       req.Query,
		RequesterID: requesterUserID,
		OnlyPublic:  req.OnlyPublic,
		OwnerUserID: owner,
		Limit:       limit,
		Offset:      req.Offset,
	}

	pls, err := s.playlists.Search(ctx, params)
	if err != nil {
		return nil, 0, err
	}

	var next uint32
	if uint32(len(pls)) == limit {
		next = req.Offset + uint32(len(pls))
	} else {
		next = 0
	}

	return pls, next, nil
}
