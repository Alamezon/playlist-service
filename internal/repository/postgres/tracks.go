package postgres

import (
	"context"
	"errors"

	"github.com/Alamezon/playlist-service/internal/domain"
	"github.com/Alamezon/playlist-service/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TracksRepo struct {
	pool *pgxpool.Pool
}

func (r TracksRepo) AddTrack(ctx context.Context, playlistID string, trackID string, position int) error {
	// Если position < 0 — будем append (возьмём max(position)+1)
	// На этапе 2 это достаточно.
	if position < 0 {
		const q = `
INSERT INTO playlist_tracks (playlist_id, track_id, position)
VALUES (
  $1,
  $2,
  COALESCE((SELECT MAX(position) + 1 FROM playlist_tracks WHERE playlist_id = $1), 0)
)
`
		_, err := r.pool.Exec(ctx, q, playlistID, trackID)
		return mapErrTrack(err)
	}

	const q = `
INSERT INTO playlist_tracks (playlist_id, track_id, position)
VALUES ($1, $2, $3)
`
	_, err := r.pool.Exec(ctx, q, playlistID, trackID, position)
	return mapErrTrack(err)
}

func (r TracksRepo) RemoveTrack(ctx context.Context, playlistID string, trackID string) error {
	const q = `DELETE FROM playlist_tracks WHERE playlist_id = $1 AND track_id = $2`
	ct, err := r.pool.Exec(ctx, q, playlistID, trackID)
	if err != nil {
		return mapErrTrack(err)
	}
	if ct.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r TracksRepo) ListTracks(ctx context.Context, playlistID string, limit, offset int) ([]domain.PlaylistTrack, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	const q = `
SELECT playlist_id, track_id, position, added_at
FROM playlist_tracks
WHERE playlist_id = $1
ORDER BY position ASC
LIMIT $2 OFFSET $3
`
	rows, err := r.pool.Query(ctx, q, playlistID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.PlaylistTrack, 0)
	for rows.Next() {
		var t domain.PlaylistTrack
		if err := rows.Scan(&t.PlaylistID, &t.TrackID, &t.Position, &t.AddedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func mapErrTrack(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		// 23505 — уникальный ключ (например, уже добавили track в playlist)
		if pgErr.Code == "23505" {
			return repository.ErrConflict
		}
		// 23503 — foreign_key_violation (playlist_id не существует)
		if pgErr.Code == "23503" {
			return repository.ErrNotFound
		}
	}
	return err
}
