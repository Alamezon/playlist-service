package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	
	"github.com/Alamezon/playlist-service/internal/domain"
	"github.com/Alamezon/playlist-service/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PlaylistRepo struct {
	pool *pgxpool.Pool
}

func (r PlaylistRepo) Create(ctx context.Context, p *domain.Playlist) (*domain.Playlist, error) {
	const q = `
INSERT INTO playlists (owner_user_id, title, description, is_public)
VALUES ($1, $2, $3, $4)
RETURNING id, owner_user_id, title, description, is_public, like_count, created_at, updated_at
`
	row := r.pool.QueryRow(ctx, q, p.OwnerUserID, p.Title, p.Description, p.IsPublic)

	var out domain.Playlist
	if err := row.Scan(&out.ID, &out.OwnerUserID, &out.Title, &out.Description, &out.IsPublic, &out.LikeCount, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, mapErr(err)
	}
	return &out, nil
}

func (r PlaylistRepo) GetByID(ctx context.Context, id string) (*domain.Playlist, error) {
	const q = `
SELECT id, owner_user_id, title, description, is_public, like_count, created_at, updated_at
FROM playlists
WHERE id = $1
`
	row := r.pool.QueryRow(ctx, q, id)

	var out domain.Playlist
	if err := row.Scan(&out.ID, &out.OwnerUserID, &out.Title, &out.Description, &out.IsPublic, &out.LikeCount, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, mapErr(err)
	}
	return &out, nil
}

func (r PlaylistRepo) Update(ctx context.Context, p *domain.Playlist) (*domain.Playlist, error) {
	// updated_at проставляем на уровне SQL
	const q = `
UPDATE playlists
SET title = $2,
    description = $3,
    is_public = $4,
    updated_at = now()
WHERE id = $1
RETURNING id, owner_user_id, title, description, is_public, like_count, created_at, updated_at
`
	row := r.pool.QueryRow(ctx, q, p.ID, p.Title, p.Description, p.IsPublic)

	var out domain.Playlist
	if err := row.Scan(&out.ID, &out.OwnerUserID, &out.Title, &out.Description, &out.IsPublic, &out.LikeCount, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, mapErr(err)
	}
	return &out, nil
}

func (r PlaylistRepo) Delete(ctx context.Context, id string) error {
	const q = `DELETE FROM playlists WHERE id = $1`
	ct, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return mapErr(err)
	}
	if ct.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// mapErr приводит pgx ошибки к ошибкам репозитория.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return repository.ErrConflict
		}
	}
	return err
}

func (r *PlaylistRepo) Search(ctx context.Context, p repository.PlaylistSearchParams) ([]*domain.Playlist, error) {
	limit := p.Limit
	if limit == 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	// Базовый запрос
	q := `
SELECT id, owner_user_id, title, description, is_public, like_count, created_at, updated_at
FROM playlists
WHERE 1=1
`
	args := []any{}
	argN := 1

	// Текстовый поиск
	if strings.TrimSpace(p.Query) != "" {
		q += fmt.Sprintf(` AND (title ILIKE '%%' || $%d || '%%' OR description ILIKE '%%' || $%d || '%%')`, argN, argN)
		args = append(args, p.Query)
		argN++
	}

	// Фильтры доступа/видимости
	if p.OnlyPublic {
		q += ` AND is_public = true`
	} else if strings.TrimSpace(p.OwnerUserID) != "" {
		// owner filter: просто фильтруем по owner (проверку прав делаем выше в service)
		q += fmt.Sprintf(` AND owner_user_id = $%d`, argN)
		args = append(args, p.OwnerUserID)
		argN++
	} else {
		// по умолчанию: public + свои private
		q += fmt.Sprintf(` AND (is_public = true OR owner_user_id = $%d)`, argN)
		args = append(args, p.RequesterID)
		argN++
	}

	// Сортировка + пагинация
	q += ` ORDER BY updated_at DESC, id DESC`
	q += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, argN, argN+1)
	args = append(args, int64(limit), int64(p.Offset))

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.Playlist, 0, limit)
	for rows.Next() {
		var pl domain.Playlist
		if err := rows.Scan(
			&pl.ID,
			&pl.OwnerUserID,
			&pl.Title,
			&pl.Description,
			&pl.IsPublic,
			&pl.LikeCount,
			&pl.CreatedAt,
			&pl.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, &pl)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}
