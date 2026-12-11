package cache

import (
	"context"
	"time"

	"github.com/pratamaze/golang-backend-architecture/internal/model"
)

// NoopCache disables caching while preserving the cache port contract.
type NoopCache struct{}

// NewNoopCache creates a cache that always misses.
func NewNoopCache() *NoopCache {
	return &NoopCache{}
}

// GetArticle always reports a cache miss.
func (*NoopCache) GetArticle(context.Context, int64) (model.Article, bool, error) {
	return model.Article{}, false, nil
}

// SetArticle discards an article.
func (*NoopCache) SetArticle(context.Context, model.Article, time.Duration) error {
	return nil
}

// DeleteArticle discards an invalidation request.
func (*NoopCache) DeleteArticle(context.Context, int64) error {
	return nil
}
