package outbound

import (
	"bytes"
	"context"
	"io"
	"net/http"

	"github.com/Benjamintlj/http-framework/logger"
)

// Audit logs outbound requests and their responses, including their bodies.
func Audit(next RequestFunc) RequestFunc {
	return func(ctx context.Context, method, url string, body io.Reader, headers ...Header) (*http.Response, error) {
		var requestBody []byte
		if body != nil {
			var err error
			requestBody, err = io.ReadAll(body)
			if err != nil {
				return nil, err
			}
			body = bytes.NewReader(requestBody)
		}

		logger.Info(ctx, "outbound request", "method", method, "url", url, "headers", headers, "body", string(requestBody))
		response, err := next(ctx, method, url, body, headers...)
		if err != nil {
			return response, err
		}

		var responseBody []byte
		if response.Body != nil {
			original := response.Body
			responseBody, err = io.ReadAll(original)
			if err != nil {
				_ = original.Close()
				return nil, err
			}
			response.Body = &auditBody{Reader: bytes.NewReader(responseBody), Closer: original}
		}
		logger.Info(ctx, "outbound response", "method", method, "url", url, "status", response.StatusCode, "headers", response.Header, "body", string(responseBody))
		return response, nil
	}
}

type auditBody struct {
	io.Reader
	io.Closer
}
