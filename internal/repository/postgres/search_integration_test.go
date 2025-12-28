package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/Alamezon/playlist-service/internal/domain"
	"github.com/Alamezon/playlist-service/internal/repository"
	"github.com/Alamezon/playlist-service/internal/repository/postgres/testutil"
	"github.com/google/uuid"
)

func TestPostgres_Playlists_Search_Visibility(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// У тебя: StartPostgres(ctx) -> (*TestDB, error)
	db, err := testutil.StartPostgres(ctx)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}

	defer func() { _ = db.Stop(context.Background()) }()
	
	// У тебя New(...) ожидает *pgxpool.Pool
	repos := New(db.Pool)

	pubU1 := mustCreatePlaylist(t, ctx, &repos.Playlists, "user-1", "Chill Vibes", "lofi", true)
	privU1 := mustCreatePlaylist(t, ctx, &repos.Playlists, "user-1", "Private Notes", "secret", false)
	pubU2 := mustCreatePlaylist(t, ctx, &repos.Playlists, "user-2", "Workout", "gym", true)

	// 1) requester=user-1: public всех + свои private
	got1, err := repos.Playlists.Search(ctx, repository.PlaylistSearchParams{
		Query:       "",
		RequesterID: "user-1",
		OnlyPublic:  false,
		OwnerUserID: "",
		Limit:       100,
		Offset:      0,
	})
	if err != nil {
		t.Fatalf("search user-1: %v", err)
	}
	assertContainsIDs(t, got1, pubU1, privU1, pubU2)

	// 2) requester=user-2: public всех, но НЕ private user-1
	got2, err := repos.Playlists.Search(ctx, repository.PlaylistSearchParams{
		Query:       "",
		RequesterID: "user-2",
		OnlyPublic:  false,
		OwnerUserID: "",
		Limit:       100,
		Offset:      0,
	})
	if err != nil {
		t.Fatalf("search user-2: %v", err)
	}
	assertContainsIDs(t, got2, pubU1, pubU2)
	assertNotContainsID(t, got2, privU1)

	// 3) only_public=true
	got3, err := repos.Playlists.Search(ctx, repository.PlaylistSearchParams{
		Query:       "",
		RequesterID: "user-1",
		OnlyPublic:  true,
		OwnerUserID: "",
		Limit:       100,
		Offset:      0,
	})
	if err != nil {
		t.Fatalf("search only_public: %v", err)
	}
	assertContainsIDs(t, got3, pubU1, pubU2)
	assertNotContainsID(t, got3, privU1)

	// 4) поиск по тексту (ILIKE, без учёта регистра)
	got4, err := repos.Playlists.Search(ctx, repository.PlaylistSearchParams{
		Query:       "CHILL",
		RequesterID: "user-2",
		OnlyPublic:  false,
		OwnerUserID: "",
		Limit:       100,
		Offset:      0,
	})
	if err != nil {
		t.Fatalf("search query: %v", err)
	}
	assertContainsIDs(t, got4, pubU1)
}

func mustCreatePlaylist(t *testing.T, ctx context.Context, repo repository.PlaylistRepository, owner, title, desc string, isPublic bool) string {
	t.Helper()

	now := time.Now().UTC()
	p := &domain.Playlist{
		ID:          uuid.NewString(),
		OwnerUserID: owner,
		Title:       title,
		Description: desc,
		IsPublic:    isPublic,
		LikeCount:   0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	created, err := repo.Create(ctx, p)
	if err != nil {
		t.Fatalf("create playlist: %v", err)
	}
	return created.ID
}

func assertContainsIDs(t *testing.T, pls []*domain.Playlist, ids ...string) {
	t.Helper()
	set := map[string]bool{}
	for _, p := range pls {
		set[p.ID] = true
	}
	for _, id := range ids {
		if !set[id] {
			t.Fatalf("expected to contain id=%s", id)
		}
	}
}

func assertNotContainsID(t *testing.T, pls []*domain.Playlist, id string) {
	t.Helper()
	for _, p := range pls {
		if p.ID == id {
			t.Fatalf("expected NOT to contain id=%s", id)
		}
	}
}
