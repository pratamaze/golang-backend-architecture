package config

import (
	"io"
	"log/slog"
)

// NewLogger creates the application's structured JSON logger.
func NewLogger(output io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level}))
}
