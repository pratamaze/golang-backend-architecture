package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/pratamaze/golang-backend-architecture/internal/model"
	kafka "github.com/segmentio/kafka-go"
)

const publishTimeout = 2 * time.Second

// KafkaPublisher sends article events to Kafka.
type KafkaPublisher struct {
	writer *kafka.Writer
}

// NewKafkaPublisher creates an event publisher for the provided brokers and topic.
func NewKafkaPublisher(brokers []string, topic string) *KafkaPublisher {
	return &KafkaPublisher{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(brokers...),
			Topic:    topic,
			Balancer: &kafka.LeastBytes{},
		},
	}
}

// PublishArticleCreated publishes a committed article.created event.
func (p *KafkaPublisher) PublishArticleCreated(_ context.Context, event model.ArticleCreatedEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal article.created: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
	defer cancel()

	if err := p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(event.EventID),
		Value: payload,
		Time:  event.OccurredAt,
	}); err != nil {
		return fmt.Errorf("publish article.created: %w", err)
	}

	return nil
}

// Close releases the underlying Kafka writer resources.
func (p *KafkaPublisher) Close() error {
	return p.writer.Close()
}
