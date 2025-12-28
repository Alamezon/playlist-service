package domain

import "time"

type Playlist struct {
	ID          string
	OwnerUserID string
	Title       string
	Description string
	IsPublic    bool
	LikeCount   uint64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type PlaylistTrack struct {
	PlaylistID string
	TrackID    string
	Position   int
	AddedAt    time.Time
}

type PlaylistLike struct {
	PlaylistID string
	UserID     string
	CreatedAt  time.Time
}
