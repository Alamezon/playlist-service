package search

import (
	"context"

	searchv1 "github.com/Alamezon/playlist-service/gen/search/v1"
)

type NoopClient struct{}

func NewNoopClient() *NoopClient { return &NoopClient{} }

func (c *NoopClient) Execute(ctx context.Context, req *searchv1.SearchRequest) (*searchv1.SearchResponse, error) {
	// Возвращаем пустой ответ без ошибок — для этапа 1 этого достаточно.
	return &searchv1.SearchResponse{}, nil
}

func (c *NoopClient) TrackExists(ctx context.Context, trackID string) (bool, error) {
	// dev: считаем, что любой трек существует
	return true, nil
}
