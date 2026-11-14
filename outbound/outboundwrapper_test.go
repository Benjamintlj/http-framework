package outbound_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Benjamintlj/http-framework/outbound"
)

func TestDoRequest(t *testing.T) {
	outbound.New()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/example" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != "hello" {
			t.Errorf("body = %q, error = %v", body, err)
		}
		if got := r.Header.Values("X-Test"); len(got) != 2 || got[0] != "one" || got[1] != "two" {
			t.Errorf("headers = %v", got)
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	response, err := outbound.DoRequest(context.Background(), http.MethodPut, server.URL+"/example", strings.NewReader("hello"), outbound.Header{Name: "X-Test", Value: "one"}, outbound.Header{Name: "X-Test", Value: "two"})
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want %d", response.StatusCode, http.StatusCreated)
	}
}

func TestMiddlewareOrder(t *testing.T) {
	var calls []string
	middleware := func(name string) outbound.CallStack {
		return func(next outbound.RequestFunc) outbound.RequestFunc {
			return func(ctx context.Context, method, url string, body io.Reader, headers ...outbound.Header) (*http.Response, error) {
				calls = append(calls, name+" before")
				response, err := next(ctx, method, url, body, headers...)
				calls = append(calls, name+" after")
				return response, err
			}
		}
	}
	outbound.New(middleware("first"), middleware("second"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	response, err := outbound.DoRequest(context.Background(), http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if got := strings.Join(calls, ", "); got != "first before, second before, second after, first after" {
		t.Errorf("middleware order = %s", got)
	}
}
