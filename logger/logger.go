// Package logger provides request-scoped loggers.
package logger

import (
	"context"
	"log/slog"
	"os"
)

type contextKey struct{}

// AddValue returns a context with a logger containing the additional field.
func AddValue(ctx context.Context, key string, value any) context.Context {
	return context.WithValue(ctx, contextKey{}, fromContext(ctx).With(key, value))
}

// fromContext returns the request logger, or the default logger if absent.
func fromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(contextKey{}).(*slog.Logger); ok && l != nil {
		return l
	}
	return slog.Default()
}

// Info logs an informational message with the context logger.
func Info(ctx context.Context, msg string, args ...any) {
	fromContext(ctx).InfoContext(ctx, msg, args...)
}

// Warn logs a warning with the context logger.
func Warn(ctx context.Context, msg string, args ...any) {
	fromContext(ctx).WarnContext(ctx, msg, args...)
}

// Error logs an error with the context logger.
func Error(ctx context.Context, msg string, args ...any) {
	fromContext(ctx).ErrorContext(ctx, msg, args...)
}

// Fatal logs an error with the context logger and exits the process with status 1.
func Fatal(ctx context.Context, msg string, args ...any) {
	fromContext(ctx).Log(ctx, slog.LevelError, msg, args...)
	os.Exit(1)
}
