package playlist

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Alamezon/playlist-service/internal/domain"
	"github.com/Alamezon/playlist-service/internal/repository"
)

type fakeRepo struct {
	byID map[string]*domain.Playlist
}

func (f *fakeRepo) Search(ctx context.Context, p repository.PlaylistSearchParams) ([]*domain.Playlist, error) {
	// для текущих тестов (create/get/update/delete) это не используется,
	// поэтому можно вернуть пустой результат.
	return []*domain.Playlist{}, nil
}

func (f *fakeRepo) Create(ctx context.Context, p *domain.Playlist) (*domain.Playlist, error) {
	out := *p
	out.ID = "id-1"
	out.CreatedAt = time.Now()
	out.UpdatedAt = out.CreatedAt
	f.byID[out.ID] = &out
	return &out, nil
}

func (f *fakeRepo) GetByID(ctx context.Context, id string) (*domain.Playlist, error) {
	p, ok := f.byID[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *p
	return &cp, nil
}

func (f *fakeRepo) Update(ctx context.Context, p *domain.Playlist) (*domain.Playlist, error) {
	if _, ok := f.byID[p.ID]; !ok {
		return nil, repository.ErrNotFound
	}
	cp := *p
	cp.UpdatedAt = time.Now()
	f.byID[p.ID] = &cp
	return &cp, nil
}

func (f *fakeRepo) Delete(ctx context.Context, id string) error {
	if _, ok := f.byID[id]; !ok {
		return repository.ErrNotFound
	}
	delete(f.byID, id)
	return nil
}

type fakeTracksRepo struct{}

func (f fakeTracksRepo) AddTrack(ctx context.Context, playlistID, trackID string, position int) error {
	return nil
}
func (f fakeTracksRepo) RemoveTrack(ctx context.Context, playlistID, trackID string) error {
	return nil
}
func (f fakeTracksRepo) ListTracks(ctx context.Context, playlistID string, limit, offset int) ([]domain.PlaylistTrack, error) {
	return []domain.PlaylistTrack{}, nil
}

func TestCreateValidation(t *testing.T) {
	s := New(&fakeRepo{byID: map[string]*domain.Playlist{}}, fakeTracksRepo{}, nil, false, false)

	_, err := s.Create(context.Background(), "user-1", "", "desc", true)
	if err == nil {
		t.Fatalf("expected validation error")
	}
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got: %v", err)
	}
}

func TestGetPrivateForbidden(t *testing.T) {
	r := &fakeRepo{byID: map[string]*domain.Playlist{
		"p1": {
			ID:          "p1",
			OwnerUserID: "user-1",
			Title:       "Private",
			Description: "",
			IsPublic:    false,
		},
	}}
	s := New(r, fakeTracksRepo{}, nil, false, false)

	_, err := s.Get(context.Background(), "user-2", "p1")
	if err == nil {
		t.Fatalf("expected forbidden")
	}
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got: %v", err)
	}
}

func TestUpdateForbidden(t *testing.T) {
	r := &fakeRepo{byID: map[string]*domain.Playlist{
		"p1": {
			ID:          "p1",
			OwnerUserID: "user-1",
			Title:       "A",
			Description: "",
			IsPublic:    true,
		},
	}}
	s := New(r, fakeTracksRepo{}, nil, false, false)

	title := "B"
	_, err := s.Update(context.Background(), "user-2", UpdatePatch{
		PlaylistID: "p1",
		Title:      &title,
	})
	if err == nil {
		t.Fatalf("expected forbidden")
	}
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got: %v", err)
	}
}

func TestDeleteForbidden(t *testing.T) {
	r := &fakeRepo{byID: map[string]*domain.Playlist{
		"p1": {
			ID:          "p1",
			OwnerUserID: "user-1",
			Title:       "A",
			Description: "",
			IsPublic:    true,
		},
	}}
	s := New(r, fakeTracksRepo{}, nil, false, false)

	err := s.Delete(context.Background(), "user-2", "p1")
	if err == nil {
		t.Fatalf("expected forbidden")
	}
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got: %v", err)
	}
}

func TestUpdatePatchAppliesOnlyProvidedFields(t *testing.T) {
	r := &fakeRepo{byID: map[string]*domain.Playlist{
		"p1": {
			ID:          "p1",
			OwnerUserID: "user-1",
			Title:       "Old",
			Description: "OldDesc",
			IsPublic:    false,
		},
	}}
	s := New(r, fakeTracksRepo{}, nil, false, false)

	newTitle := "New"
	updated, err := s.Update(context.Background(), "user-1", UpdatePatch{
		PlaylistID: "p1",
		Title:      &newTitle,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Title != "New" {
		t.Fatalf("title not updated: %+v", updated)
	}
	if updated.Description != "OldDesc" {
		t.Fatalf("description should stay the same: %+v", updated)
	}
	if updated.IsPublic != false {
		t.Fatalf("is_public should stay the same: %+v", updated)
	}
}

func TestUpdateValidationEmptyTitle(t *testing.T) {
	r := &fakeRepo{byID: map[string]*domain.Playlist{
		"p1": {
			ID:          "p1",
			OwnerUserID: "user-1",
			Title:       "Old",
			Description: "OldDesc",
			IsPublic:    false,
		},
	}}
	s := New(r, fakeTracksRepo{}, nil, false, false)

	empty := "   "
	_, err := s.Update(context.Background(), "user-1", UpdatePatch{
		PlaylistID: "p1",
		Title:      &empty,
	})
	if err == nil {
		t.Fatalf("expected validation error")
	}
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got: %v", err)
	}
	if !strings.Contains(err.Error(), "title") {
		t.Fatalf("expected title in error message, got: %v", err)
	}
}

func TestService_Search_OwnerFilterForbidden(t *testing.T) {
	svc := New(&fakeRepo{}, fakeTracksRepo{}, nil, false, false)

	_, _, err := svc.Search(context.Background(), "user-2", SearchRequest{
		OwnerUserID: "user-1",
		Query:       "x",
		Limit:       10,
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}
