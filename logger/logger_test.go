package logger_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/Benjamintlj/http-framework/logger"
)

func TestContextLogger(t *testing.T) {
	ctx := context.Background()
	if logger.FromContext(ctx) != slog.Default() {
		t.Fatal("missing logger should use default")
	}
	var output bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	ctx = logger.AddValue(ctx, "first", "one")
	ctx = logger.AddValue(ctx, "second", "two")
	logger.FromContext(ctx).Info("test")
	if !strings.Contains(output.String(), `"first":"one"`) || !strings.Contains(output.String(), `"second":"two"`) {
		t.Fatalf("missing logger fields: %s", output.String())
	}
}
