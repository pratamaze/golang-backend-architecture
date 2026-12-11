package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	validator "github.com/go-playground/validator/v10"
	"github.com/pratamaze/golang-backend-architecture/internal/apperror"
	"github.com/pratamaze/golang-backend-architecture/internal/model"
	kafka "github.com/segmentio/kafka-go"
)

// ArticleCreatedHandler validates and logs article.created events.
type ArticleCreatedHandler struct {
	validate *validator.Validate
	logger   *slog.Logger
}

// NewArticleCreatedHandler creates a Kafka message handler for article events.
func NewArticleCreatedHandler(validate *validator.Validate, logger *slog.Logger) *ArticleCreatedHandler {
	return &ArticleCreatedHandler{validate: validate, logger: logger}
}

// Process validates an event payload and logs it.
func (h *ArticleCreatedHandler) Process(_ context.Context, message kafka.Message) error {
	var event model.ArticleCreatedEvent
	if err := json.Unmarshal(message.Value, &event); err != nil {
		return apperror.New(apperror.Invalid, fmt.Errorf("decode article event: %w", err))
	}

	if err := h.validate.Struct(event); err != nil {
		return apperror.New(apperror.Invalid, fmt.Errorf("validate article event: %w", err))
	}

	h.logger.Info("consume article.created",
		"event_id", event.EventID,
		"article_id", event.Article.ID,
		"partition", message.Partition,
		"offset", message.Offset,
	)

	return nil
}
