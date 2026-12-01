// Package logx builds the process's structured JSON logger.
package logx

import (
	"io"
	"log/slog"
)

// NewHandler returns a JSON handler that writes lines at level and above to w.
func NewHandler(w io.Writer, level slog.Level) slog.Handler {
	return slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
}

// WithComponent returns a logger on h whose every line carries component.
func WithComponent(h slog.Handler, component string) *slog.Logger {
	return slog.New(h).With(slog.String("component", component))
}
