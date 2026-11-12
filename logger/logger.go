// Package logger provides request-scoped loggers.
package logger

import (
	"context"
	"log/slog"
)

type contextKey struct{}

// AddValue returns a context with a logger containing the additional field.
func AddValue(ctx context.Context, key string, value any) context.Context {
	return context.WithValue(ctx, contextKey{}, FromContext(ctx).With(key, value))
}

// FromContext returns the request logger, or the default logger if absent.
func FromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(contextKey{}).(*slog.Logger); ok && l != nil {
		return l
	}
	return slog.Default()
}
