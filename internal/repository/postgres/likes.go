package postgres

import (
	"context"
	"errors"

	"github.com/Alamezon/playlist-service/internal/repository"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LikesRepo struct {
	pool *pgxpool.Pool
}

func (r LikesRepo) Like(ctx context.Context, playlistID string, userID string) error {
	// Транзакция: вставка лайка + инкремент счётчика
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx,
		`INSERT INTO playlist_likes (playlist_id, user_id) VALUES ($1, $2)`,
		playlistID, userID,
	)
	if err != nil {
		// 23505 — уже лайкнул (идемпотентность можно считать успехом или конфликтом).
		// Пока возвращаем conflict — потом решим на уровне сервиса.
		return mapErrLike(err)
	}

	_, err = tx.Exec(ctx,
		`UPDATE playlists SET like_count = like_count + 1 WHERE id = $1`,
		playlistID,
	)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}

func (r LikesRepo) Unlike(ctx context.Context, playlistID string, userID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	ct, err := tx.Exec(ctx,
		`DELETE FROM playlist_likes WHERE playlist_id = $1 AND user_id = $2`,
		playlistID, userID,
	)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return repository.ErrNotFound
	}

	_, err = tx.Exec(ctx,
		`UPDATE playlists SET like_count = GREATEST(like_count - 1, 0) WHERE id = $1`,
		playlistID,
	)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return nil
}

func mapErrLike(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return repository.ErrConflict
		}
		if pgErr.Code == "23503" {
			return repository.ErrNotFound
		}
	}
	return err
}
