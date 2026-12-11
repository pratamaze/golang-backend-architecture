package model

import "time"

// Event contains metadata shared by published events.
type Event struct {
	EventID    string    `json:"event_id" validate:"required"`
	Type       string    `json:"type" validate:"required"`
	OccurredAt time.Time `json:"occurred_at" validate:"required"`
}
