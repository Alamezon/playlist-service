package postgres

import "github.com/jackc/pgx/v5/pgxpool"

type Repos struct {
	Playlists PlaylistRepo
	Tracks    TracksRepo
	Likes     LikesRepo
}

func New(pool *pgxpool.Pool) *Repos {
	return &Repos{
		Playlists: PlaylistRepo{pool: pool},
		Tracks:    TracksRepo{pool: pool},
		Likes:     LikesRepo{pool: pool},
	}
}
