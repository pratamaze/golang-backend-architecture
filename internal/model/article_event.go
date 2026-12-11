package model

// ArticleCreatedEvent is emitted after an article has been committed.
type ArticleCreatedEvent struct {
	Event
	Article Article `json:"article" validate:"required"`
}
