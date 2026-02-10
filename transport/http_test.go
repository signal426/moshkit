package transport

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/signal426/moshkit/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type capturedRequest struct {
	Method  string
	Path    string
	Headers http.Header
	Body    []byte
}

func TestHTTPClient(t *testing.T) {
	t.Parallel()

	const (
		apiKey    = "test-api-key"
		userAgent = "My-Go-Client/v1"
	)

	var (
		mu   sync.Mutex
		seen []capturedRequest
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = r.Body.Close()

		mu.Lock()
		seen = append(seen, capturedRequest{
			Method:  r.Method,
			Path:    r.URL.Path,
			Headers: r.Header.Clone(),
			Body:    body,
		})
		mu.Unlock()

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)

	client := NewClient(
		request.Host(srv.URL),
		WithClient(srv.Client()),
		WithHeader("x-api-key", apiKey),
		WithUserAgent(userAgent),
		WithRetryConfig(
			0,
			10*time.Millisecond,
			10*time.Millisecond,
		),
	)

	ctx := context.Background()
	path := *request.NewPath(request.Resource("/v1/users")).WithSegment("abc123")

	t.Run("it should set auth, user-agent, no body for GET", func(t *testing.T) {
		_, err := client.Get(ctx, path)
		require.NoError(t, err)

		req := popLast(t, &mu, &seen)

		assert.Equal(t, http.MethodGet, req.Method)
		assert.Equal(t, path.Value, req.Path)

		assert.Equal(t, apiKey, req.Headers.Get("x-api-key"))
		assert.Equal(t, userAgent, req.Headers.Get("User-Agent"))

		assert.Equal(t, "", req.Headers.Get("Content-Type"))
	})

	t.Run("it should set auth, user-agent, content-type, and body for POST", func(t *testing.T) {
		body := map[string]any{"name": "alice", "n": 3}

		_, err := client.Post(ctx, path, body)
		require.NoError(t, err)

		req := popLast(t, &mu, &seen)

		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, path.Value, req.Path)

		assert.Equal(t, apiKey, req.Headers.Get("x-api-key"))
		assert.Equal(t, userAgent, req.Headers.Get("User-Agent"))
		assert.Equal(t, "application/json", req.Headers.Get("Content-Type"))

		var got map[string]any
		require.NoError(t, json.Unmarshal(req.Body, &got))
		assert.Equal(t, "alice", got["name"])
		assert.Equal(t, float64(3), got["n"])
	})

	t.Run("it should set auth, user-agent, content-type, and body for PATCH", func(t *testing.T) {
		body := map[string]any{"op": "replace", "value": "bob"}

		_, err := client.Patch(ctx, path, body)
		require.NoError(t, err)

		req := popLast(t, &mu, &seen)

		assert.Equal(t, http.MethodPatch, req.Method)
		assert.Equal(t, path.Value, req.Path)

		assert.Equal(t, apiKey, req.Headers.Get("x-api-key"))
		assert.Equal(t, userAgent, req.Headers.Get("User-Agent"))
		assert.Equal(t, "application/json", req.Headers.Get("Content-Type"))

		var got map[string]any
		require.NoError(t, json.Unmarshal(req.Body, &got))
		assert.Equal(t, "replace", got["op"])
		assert.Equal(t, "bob", got["value"])
	})

	t.Run("it should set auth, user-agent, content-type, no body for DELETE", func(t *testing.T) {
		_, err := client.Del(ctx, path)
		require.NoError(t, err)

		req := popLast(t, &mu, &seen)

		assert.Equal(t, http.MethodDelete, req.Method)
		assert.Equal(t, path.Value, req.Path)

		assert.Equal(t, apiKey, req.Headers.Get("x-api-key"))
		assert.Equal(t, userAgent, req.Headers.Get("User-Agent"))
		assert.Equal(t, "application/json", req.Headers.Get("Content-Type"))

		assert.Len(t, req.Body, 0)
	})
}

func popLast(t *testing.T, mu *sync.Mutex, seen *[]capturedRequest) capturedRequest {
	t.Helper()

	mu.Lock()
	defer mu.Unlock()

	require.NotEmpty(t, *seen)
	req := (*seen)[len(*seen)-1]
	*seen = (*seen)[:len(*seen)-1]
	return req
}
