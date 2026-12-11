package messaging

import (
	"context"

	"github.com/pratamaze/golang-backend-architecture/internal/model"
)

// NoopPublisher discards events while Kafka is disabled.
type NoopPublisher struct{}

// NewNoopPublisher creates a publisher that discards events.
func NewNoopPublisher() *NoopPublisher {
	return &NoopPublisher{}
}

// PublishArticleCreated discards the event.
func (*NoopPublisher) PublishArticleCreated(context.Context, model.ArticleCreatedEvent) error {
	return nil
}
