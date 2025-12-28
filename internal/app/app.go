package app

import (
	"context"
	"fmt"
	"time"

	grpcapi "github.com/Alamezon/playlist-service/internal/api/grpc"
	"github.com/Alamezon/playlist-service/internal/clients/auth"
	"github.com/Alamezon/playlist-service/internal/clients/search"
	"github.com/Alamezon/playlist-service/internal/config"
	pgrepo "github.com/Alamezon/playlist-service/internal/repository/postgres"
	playlistsvc "github.com/Alamezon/playlist-service/internal/service/playlist"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

type App struct {
	PlaylistServer   *grpcapi.PlaylistServer
	UnaryInterceptor grpc.UnaryServerInterceptor
	closers          []func() error
}

func (a *App) Close() error {
	var firstErr error
	for _, c := range a.closers {
		if err := c(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func New(dbPool *pgxpool.Pool, cfg config.Config) (*App, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// ---- auth client ----
	var authClient auth.Client
	var authCloser func() error

	if cfg.AuthAddr != "" {
		c, err := auth.NewGRPCClient(ctx, cfg.AuthAddr, cfg.AuthTimeout)
		if err != nil {
			return nil, fmt.Errorf("init auth grpc client: %w", err)
		}
		authClient = c
		authCloser = c.Close
	} else {
		authClient = auth.NewNoop()
	}

	// ---- search client (нужен для validate tracks) ----
	var searchClient search.Client
	var searchCloser func() error

	if cfg.SearchAddr != "" {
		c, err := search.NewGRPCClient(ctx, cfg.SearchAddr, cfg.SearchTimeout)
		if err != nil {
			if authCloser != nil {
				_ = authCloser()
			}
			return nil, fmt.Errorf("init search grpc client: %w", err)
		}
		searchClient = c
		searchCloser = c.Close
	} else {
		searchClient = search.NewNoopClient()
	}

	// ---- repositories + service ----
	repos := pgrepo.New(dbPool)

	// playlistsvc.New ожидает repository.PlaylistRepository.
	// Search у PlaylistRepo с pointer receiver => передаём &repos.Playlists.
	plService := playlistsvc.New(
		&repos.Playlists,
		repos.Tracks,
		searchClient,
		cfg.ValidateTracks,
		cfg.ValidateTracksStrict,
	)

	// ---- auth interceptor ----
	// В задании auth должен быть “настоящим”, поэтому в auth-required режиме
	// fallback x-user-id выключаем.
	//allowDevUserID := !cfg.AuthRequired
	ai := grpcapi.NewAuthInterceptor(authClient, false)

	a := &App{
		PlaylistServer:   grpcapi.NewPlaylistServer(authClient, plService),
		UnaryInterceptor: ai.Unary(),
	}

	if authCloser != nil {
		a.closers = append(a.closers, authCloser)
	}
	if searchCloser != nil {
		a.closers = append(a.closers, searchCloser)
	}

	return a, nil
}
