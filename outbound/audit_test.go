package outbound_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/Benjamintlj/http-framework/logger"
	"github.com/Benjamintlj/http-framework/outbound"
)

func TestAudit(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	ctx := logger.AddValue(context.Background(), "correlation_id", "example-id")

	call := outbound.Audit(func(ctx context.Context, method, url string, body io.Reader, headers ...outbound.Header) (*http.Response, error) {
		if !strings.Contains(logs.String(), "outbound request") {
			t.Error("request was not logged before sending")
		}

		got, err := io.ReadAll(body)
		if err != nil || string(got) != "request body" {
			t.Errorf("request body = %q, error = %v", got, err)
		}

		return &http.Response{
			StatusCode: http.StatusCreated,
			Header:     http.Header{"X-Response": {"response-header"}},
			Body:       io.NopCloser(strings.NewReader("response body")),
		}, nil
	})

	response, err := call(
		ctx,
		http.MethodPost,
		"http://example.com/path",
		strings.NewReader("request body"),
		outbound.Header{Name: "X-Request", Value: "request-header"},
	)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	got, err := io.ReadAll(response.Body)
	if err != nil || string(got) != "response body" {
		t.Errorf("response body = %q, error = %v", got, err)
	}

	for _, value := range []string{
		"outbound request", "outbound response", "example-id",
		"POST", "http://example.com/path", "X-Request", "request-header", "request body",
		"201", "X-Response", "response-header", "response body",
	} {
		if !strings.Contains(logs.String(), value) {
			t.Errorf("log missing %q", value)
		}
	}
}
