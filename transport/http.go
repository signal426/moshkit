package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/hashicorp/go-retryablehttp"
	"github.com/signal426/moshkit/request"
)

const (
	userAgentHeader   = "User-Agent"
	contentTypeHeader = "Content-type"
	contentTypeJSON   = "application/json"
)

// Option is a functional option for configuring the HTTP client
type Option func(*options)

type options struct {
	logger     any
	client     *http.Client
	maxRetries *int
	minWait    *time.Duration
	maxWait    *time.Duration
	headers    map[string]string
}

func newOptions() *options {
	return &options{
		headers: make(map[string]string),
	}
}

func WithUserAgent(ua string) Option {
	return func(o *options) {
		o.headers[userAgentHeader] = ua
	}
}

func WithHeader(key, value string) Option {
	return func(o *options) {
		o.headers[key] = value
	}
}

// WithLogger sets the logger for the HTTP client
func WithLogger(logger any) Option {
	return func(o *options) {
		o.logger = logger
	}
}

// WithClient sets the HTTP client
func WithClient(client *http.Client) Option {
	return func(o *options) {
		o.client = client
	}
}

// WithRetryConfig sets the retry configuration for the HTTP client
func WithRetryConfig(maxRetries int, minWait, maxWait time.Duration) Option {
	return func(o *options) {
		o.maxRetries = &maxRetries
		o.minWait = &minWait
		o.maxWait = &maxWait
	}
}

// Client holds Pandium client info for making authenticated requests
type Client struct {
	host    request.Host
	rclient *retryablehttp.Client
}

// Creates a new authenticated Pandium http client
func NewClient(host request.Host, opts ...Option) *Client {

	rc := retryablehttp.NewClient()
	rc.RetryMax = 3
	rc.Logger = nil
	client := &Client{
		host:    host,
		rclient: rc,
	}

	options := newOptions()
	for _, apply := range opts {
		apply(options)
	}

	return customize(*options, client)
}

// customize applies user-supplied options to the HTTP client
func customize(options options, client *Client) *Client {

	if len(options.headers) > 0 {
		client.rclient.RequestLogHook = func(_ retryablehttp.Logger, req *http.Request, _ int) {
			for key, value := range options.headers {
				req.Header.Set(key, value)
			}
		}
	}

	if options.client != nil {
		client.rclient.HTTPClient = options.client
	}

	if options.maxRetries != nil {
		client.rclient.RetryMax = *options.maxRetries
	}

	if options.minWait != nil {
		client.rclient.RetryWaitMin = *options.minWait
	}

	if options.maxWait != nil {
		client.rclient.RetryWaitMax = *options.maxWait
	}

	return client
}

// NewURL creates a new URL with the given path and components
func (h *Client) NewURL(path request.Path) (string, error) {
	url, err := h.host.Combine(&path)
	if err != nil {
		return "", err
	}
	return url.String(), nil
}

// Get reads a single resource from Pandium. To read a list, use List()
func (h *Client) Get(ctx context.Context, path request.Path) (*http.Response, error) {
	return h.read(ctx, path)
}

// Post sends a POST request to Pandium
func (h *Client) Post(
	ctx context.Context,
	path request.Path,
	body any,
) (*http.Response, error) {
	return h.write(ctx, "POST", path, body)
}

// Patch sends a PATCH request to Pandium
func (h *Client) Patch(
	ctx context.Context,
	path request.Path,
	body any,
) (*http.Response, error) {
	return h.write(ctx, "PATCH", path, body)
}

// Del deletes data from Pandium
func (h *Client) Del(ctx context.Context, path request.Path) (*http.Response, error) {
	return h.write(ctx, "DELETE", path, nil)
}

// read reads data from Pandium
func (h *Client) read(
	ctx context.Context,
	path request.Path,
) (*http.Response, error) {
	url, err := h.NewURL(path)
	if err != nil {
		return nil, err
	}
	req, err := retryablehttp.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	return h.rclient.Do(req.WithContext(ctx))
}

// write writes the body to Pandium
func (h *Client) write(
	ctx context.Context,
	method string,
	path request.Path,
	body any,
) (*http.Response, error) {
	url, err := h.NewURL(path)
	if err != nil {
		return nil, err
	}

	var b []byte
	if body != nil {
		b, err = json.Marshal(body)
		if err != nil {
			return nil, err
		}
	}

	req, err := retryablehttp.NewRequest(method, url, b)
	if err != nil {
		return nil, err
	}

	req.Header.Set(contentTypeHeader, contentTypeJSON)

	return h.rclient.Do(req.WithContext(ctx))
}
