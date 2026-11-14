package logger

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestContextLogger(t *testing.T) {
	ctx := context.Background()
	if fromContext(ctx) != slog.Default() {
		t.Fatal("missing logger should use default")
	}
	var output bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	ctx = AddValue(ctx, "first", "one")
	ctx = AddValue(ctx, "second", "two")
	Info(ctx, "test")
	if !strings.Contains(output.String(), `"first":"one"`) || !strings.Contains(output.String(), `"second":"two"`) {
		t.Fatalf("missing logger fields: %s", output.String())
	}
}

func TestLoggingLevels(t *testing.T) {
	var output bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	ctx := AddValue(context.Background(), "correlation_id", "request-id")

	Info(ctx, "information")
	Warn(ctx, "warning")
	Error(ctx, "failure")

	for _, value := range []string{`"level":"INFO"`, `"level":"WARN"`, `"level":"ERROR"`, `"correlation_id":"request-id"`} {
		if !strings.Contains(output.String(), value) {
			t.Errorf("missing %s in %s", value, output.String())
		}
	}
}

func TestFatal(t *testing.T) {
	if os.Getenv("LOGGER_FATAL_TEST") == "1" {
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
		Fatal(AddValue(context.Background(), "correlation_id", "fatal-request"), "fatal failure")
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestFatal$")
	cmd.Env = append(os.Environ(), "LOGGER_FATAL_TEST=1")
	output, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit status 1, got %v", err)
	}
	if !strings.Contains(string(output), `"correlation_id":"fatal-request"`) || !strings.Contains(string(output), "fatal failure") {
		t.Fatalf("fatal log missing fields: %s", output)
	}
}
