package messaging

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/pratamaze/golang-backend-architecture/internal/apperror"
	kafka "github.com/segmentio/kafka-go"
)

var retryBackoff = [...]time.Duration{200 * time.Millisecond, 400 * time.Millisecond}

// MessageProcessor processes one Kafka message.
type MessageProcessor interface {
	Process(context.Context, kafka.Message) error
}

// Consumer fetches, processes, and commits Kafka messages with DLQ fallback.
type Consumer struct {
	reader    *kafka.Reader
	dlqWriter *kafka.Writer
	processor MessageProcessor
	logger    *slog.Logger
}

// NewConsumer creates a Kafka consumer for article events.
func NewConsumer(
	reader *kafka.Reader,
	dlqWriter *kafka.Writer,
	processor MessageProcessor,
	logger *slog.Logger,
) *Consumer {
	return &Consumer{
		reader:    reader,
		dlqWriter: dlqWriter,
		processor: processor,
		logger:    logger,
	}
}

// Run starts the fetch-process-commit loop until ctx is canceled.
func (c *Consumer) Run(ctx context.Context) error {
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch message: %w", err)
		}

		if err := c.handleMessage(ctx, message); err != nil {
			c.logger.Error("consume message", "error", err, "topic", message.Topic, "partition", message.Partition, "offset", message.Offset)
		}
	}
}

func (c *Consumer) handleMessage(ctx context.Context, message kafka.Message) error {
	err := c.processor.Process(ctx, message)
	if err == nil {
		return c.commitMessage(ctx, message)
	}

	if errors.Is(err, apperror.ErrInvalid) {
		if dlqErr := c.writeDLQ(ctx, message, err); dlqErr != nil {
			return dlqErr
		}
		return c.commitMessage(ctx, message)
	}

	for _, backoff := range retryBackoff {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(backoff):
		}

		err = c.processor.Process(ctx, message)
		if err == nil {
			return c.commitMessage(ctx, message)
		}
		if errors.Is(err, apperror.ErrInvalid) {
			if dlqErr := c.writeDLQ(ctx, message, err); dlqErr != nil {
				return dlqErr
			}
			return c.commitMessage(ctx, message)
		}
	}

	if dlqErr := c.writeDLQ(ctx, message, err); dlqErr != nil {
		return dlqErr
	}

	return c.commitMessage(ctx, message)
}

func (c *Consumer) writeDLQ(ctx context.Context, message kafka.Message, reason error) error {
	dlqContext, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := c.dlqWriter.WriteMessages(dlqContext, kafka.Message{
		Key:   message.Key,
		Value: message.Value,
		Time:  time.Now().UTC(),
		Headers: append(message.Headers,
			kafka.Header{Key: "x-dlq-reason", Value: []byte(reason.Error())},
		),
	}); err != nil {
		return fmt.Errorf("write dlq: %w", err)
	}

	c.logger.Warn("message sent to dlq", "topic", message.Topic, "partition", message.Partition, "offset", message.Offset)
	return nil
}

func (c *Consumer) commitMessage(ctx context.Context, message kafka.Message) error {
	if err := c.reader.CommitMessages(ctx, message); err != nil {
		return fmt.Errorf("commit message: %w", err)
	}

	return nil
}
