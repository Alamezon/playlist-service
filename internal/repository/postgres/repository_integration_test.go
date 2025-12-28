package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/Alamezon/playlist-service/internal/domain"
	"github.com/Alamezon/playlist-service/internal/repository"
	pgrepo "github.com/Alamezon/playlist-service/internal/repository/postgres"
	"github.com/Alamezon/playlist-service/internal/repository/postgres/testutil"
)

func TestPostgresRepositories(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	tdb, err := testutil.StartPostgres(ctx)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	defer func() { _ = tdb.Stop(ctx) }()

	repos := pgrepo.New(tdb.Pool)

	// --- playlists CRUD ---
	created, err := repos.Playlists.Create(ctx, &domain.Playlist{
		OwnerUserID: "user-1",
		Title:       "Chill",
		Description: "Lo-fi",
		IsPublic:    true,
	})
	if err != nil {
		t.Fatalf("create playlist: %v", err)
	}
	if created.ID == "" {
		t.Fatalf("expected id")
	}

	got, err := repos.Playlists.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get playlist: %v", err)
	}
	if got.Title != "Chill" || got.OwnerUserID != "user-1" {
		t.Fatalf("unexpected playlist: %+v", got)
	}

	got.Title = "Chill 2"
	got.Description = "Updated"
	got.IsPublic = false
	updated, err := repos.Playlists.Update(ctx, got)
	if err != nil {
		t.Fatalf("update playlist: %v", err)
	}
	if updated.Title != "Chill 2" || updated.IsPublic != false {
		t.Fatalf("unexpected updated: %+v", updated)
	}

	// --- tracks ---
	if err := repos.Tracks.AddTrack(ctx, created.ID, "track-1", -1); err != nil {
		t.Fatalf("add track-1: %v", err)
	}
	if err := repos.Tracks.AddTrack(ctx, created.ID, "track-2", -1); err != nil {
		t.Fatalf("add track-2: %v", err)
	}

	tracks, err := repos.Tracks.ListTracks(ctx, created.ID, 10, 0)
	if err != nil {
		t.Fatalf("list tracks: %v", err)
	}
	if len(tracks) != 2 {
		t.Fatalf("expected 2 tracks, got %d", len(tracks))
	}

	if err := repos.Tracks.RemoveTrack(ctx, created.ID, "track-1"); err != nil {
		t.Fatalf("remove track-1: %v", err)
	}

	// --- likes ---
	if err := repos.Likes.Like(ctx, created.ID, "user-1"); err != nil {
		t.Fatalf("like: %v", err)
	}
	// повторный лайк ожидаемо конфликт (мы так решили в репо)
	if err := repos.Likes.Like(ctx, created.ID, "user-1"); err == nil {
		t.Fatalf("expected conflict on second like")
	} else if err != repository.ErrConflict {
		t.Fatalf("expected ErrConflict, got %v", err)
	}

	if err := repos.Likes.Unlike(ctx, created.ID, "user-1"); err != nil {
		t.Fatalf("unlike: %v", err)
	}

	// --- delete playlist ---
	if err := repos.Playlists.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	_, err = repos.Playlists.GetByID(ctx, created.ID)
	if err == nil {
		t.Fatalf("expected not found")
	}
	if err != repository.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
