package search

import (
	"context"

	searchv1 "github.com/Alamezon/playlist-service/gen/search/v1"
)

// Client — интерфейс для взаимодействия с search-service.
// На этапе 1 — только чтобы компилировалось и было “заглушаемо”.
type Client interface {
	Execute(ctx context.Context, req *searchv1.SearchRequest) (*searchv1.SearchResponse, error)
	TrackExists(ctx context.Context, trackID string) (bool, error)
}


