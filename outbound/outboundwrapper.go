package outbound

import (
	"context"
	"io"
	"net/http"
	"slices"
)

// RequestFunc sends an HTTP request and returns its response or an error.
type RequestFunc func(ctx context.Context, method, url string, body io.Reader, headers ...Header) (*http.Response, error)

// CallStack wraps a request function with middleware.
type CallStack func(RequestFunc) RequestFunc

// Request holds the composed request function.
type Request struct {
	requestStack RequestFunc
}

// Header is a request header name and value.
type Header struct {
	Name  string
	Value string
}

var (
	client           *http.Client
	defaultRequester *Request

	baseCaller = func(ctx context.Context, method, url string, body io.Reader, headers ...Header) (*http.Response, error) {
		request, err := http.NewRequestWithContext(ctx, method, url, body)
		if err != nil {
			return nil, err
		}
		for _, header := range headers {
			request.Header.Add(header.Name, header.Value)
		}
		return client.Do(request)
	}
)

func init() {
	client = &http.Client{}
	defaultRequester = &Request{
		requestStack: baseCaller,
	}
}

// New configures the default requester with middleware in the order supplied.
// The first middleware is the outermost and runs first on a request.
// Call New at most once, before making concurrent requests. Without New,
// DoRequest uses the default requester without middleware.
func New(middleware ...CallStack) {
	for _, v := range slices.Backward(middleware) {
		defaultRequester.requestStack = v(defaultRequester.requestStack)
	}

	defaultRequester = &Request{
		requestStack: defaultRequester.requestStack,
	}
}

// DoRequest sends a request through the default requester. If New was called,
// it uses the middleware configured there.
// The caller must close the response body when the request succeeds.
func DoRequest(ctx context.Context, method, url string, body io.Reader, headers ...Header) (*http.Response, error) {
	return defaultRequester.requestStack(ctx, method, url, body, headers...)
}
