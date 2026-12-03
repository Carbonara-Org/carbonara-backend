package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Logger interface for logging HTTP operations
type Logger interface {
	Info(msg string, keysAndValues ...interface{})
	Error(msg string, keysAndValues ...interface{})
}

// Client is an HTTP client with retry and timeout support
type Client struct {
	HTTPClient *http.Client
	MaxRetries int
	RetryWait  time.Duration
	Timeout    time.Duration
	Logger     Logger
}

// Response wraps HTTP response with helper methods
type Response struct {
	StatusCode int
	Body       []byte
	Headers    http.Header
	Error      error
}

// JSON unmarshals response body as JSON
func (r *Response) JSON(v interface{}) error {
	if r.Error != nil {
		return r.Error
	}
	return json.Unmarshal(r.Body, v)
}

// String returns response body as string
func (r *Response) String() string {
	return string(r.Body)
}

// IsSuccess checks if status code is 2xx
func (r *Response) IsSuccess() bool {
	return r.StatusCode >= 200 && r.StatusCode < 300
}

// ClientOption is a functional option for Client
type ClientOption func(*Client)

// WithHTTPClient sets custom HTTP client
func WithHTTPClient(client *http.Client) ClientOption {
	return func(c *Client) {
		c.HTTPClient = client
	}
}

// WithMaxRetries sets maximum retry attempts
func WithMaxRetries(retries int) ClientOption {
	return func(c *Client) {
		c.MaxRetries = retries
	}
}

// WithRetryWait sets wait duration between retries
func WithRetryWait(wait time.Duration) ClientOption {
	return func(c *Client) {
		c.RetryWait = wait
	}
}

// WithTimeout sets request timeout
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		c.Timeout = timeout
	}
}

// WithLogger sets logger for HTTP operations
func WithLogger(logger Logger) ClientOption {
	return func(c *Client) {
		c.Logger = logger
	}
}

// NewClient creates a new HTTP client with options
func NewClient(opts ...ClientOption) *Client {
	client := &Client{
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		MaxRetries: 3,
		RetryWait:  time.Second,
		Timeout:    30 * time.Second,
	}

	for _, opt := range opts {
		opt(client)
	}

	return client
}

// Get performs GET request
func (c *Client) Get(ctx context.Context, url string, headers map[string]string) (*Response, error) {
	return c.do(ctx, http.MethodGet, url, nil, headers)
}

// Post performs POST request
func (c *Client) Post(ctx context.Context, url string, body interface{}, headers map[string]string) (*Response, error) {
	return c.do(ctx, http.MethodPost, url, body, headers)
}

// Put performs PUT request
func (c *Client) Put(ctx context.Context, url string, body interface{}, headers map[string]string) (*Response, error) {
	return c.do(ctx, http.MethodPut, url, body, headers)
}

// Delete performs DELETE request
func (c *Client) Delete(ctx context.Context, url string, headers map[string]string) (*Response, error) {
	return c.do(ctx, http.MethodDelete, url, nil, headers)
}

// Patch performs PATCH request
func (c *Client) Patch(ctx context.Context, url string, body interface{}, headers map[string]string) (*Response, error) {
	return c.do(ctx, http.MethodPatch, url, body, headers)
}

func (c *Client) do(ctx context.Context, method, url string, body interface{}, headers map[string]string) (*Response, error) {
	var bodyReader io.Reader
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("gagal melakukan marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	var lastErr error
	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		if attempt > 0 {
			wait := c.RetryWait * time.Duration(attempt)
			if c.Logger != nil {
				c.Logger.Info("retrying request", "attempt", attempt, "wait", wait)
			}
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		// Reset body reader for retries
		if body != nil {
			bodyBytes, _ := json.Marshal(body)
			bodyReader = bytes.NewReader(bodyBytes)
		}

		req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
		if err != nil {
			return nil, fmt.Errorf("gagal membuat request: %w", err)
		}

		// Set headers
		for key, value := range headers {
			req.Header.Set(key, value)
		}
		if body != nil && req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.HTTPClient.Do(req)
		if err != nil {
			lastErr = err
			if c.Logger != nil {
				c.Logger.Error("request failed", "error", err, "attempt", attempt)
			}
			continue
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("gagal membaca body response: %w", err)
			continue
		}

		response := &Response{
			StatusCode: resp.StatusCode,
			Body:       respBody,
			Headers:    resp.Header,
		}

		// Retry on specific status codes
		if c.shouldRetry(resp.StatusCode) {
			lastErr = fmt.Errorf("menerima status code yang dapat dicoba ulang: %d", resp.StatusCode)
			continue
		}

		return response, nil
	}

	return nil, fmt.Errorf("jumlah percobaan maksimum terlampaui: %w", lastErr)
}

func (c *Client) shouldRetry(statusCode int) bool {
	return statusCode == http.StatusTooManyRequests ||
		statusCode == http.StatusInternalServerError ||
		statusCode == http.StatusBadGateway ||
		statusCode == http.StatusServiceUnavailable ||
		statusCode == http.StatusGatewayTimeout
}

// RequestBuilder provides fluent API for building requests
type RequestBuilder struct {
	method  string
	url     string
	headers map[string]string
	query   map[string]string
	body    interface{}
	timeout time.Duration
	ctx     context.Context
	client  *Client
}

// NewRequest creates a new request builder
func NewRequest(method, url string) *RequestBuilder {
	return &RequestBuilder{
		method:  method,
		url:     url,
		headers: make(map[string]string),
		query:   make(map[string]string),
		ctx:     context.Background(),
		client:  NewClient(),
	}
}

// WithHeader adds a header
func (rb *RequestBuilder) WithHeader(key, value string) *RequestBuilder {
	rb.headers[key] = value
	return rb
}

// WithQuery adds a query parameter
func (rb *RequestBuilder) WithQuery(key, value string) *RequestBuilder {
	rb.query[key] = value
	return rb
}

// WithBody sets request body
func (rb *RequestBuilder) WithBody(body interface{}) *RequestBuilder {
	rb.body = body
	return rb
}

// WithTimeout sets request timeout
func (rb *RequestBuilder) WithTimeout(timeout time.Duration) *RequestBuilder {
	rb.timeout = timeout
	return rb
}

// WithContext sets request context
func (rb *RequestBuilder) WithContext(ctx context.Context) *RequestBuilder {
	rb.ctx = ctx
	return rb
}

// WithClient sets HTTP client
func (rb *RequestBuilder) WithClient(client *Client) *RequestBuilder {
	rb.client = client
	return rb
}

// Do executes the request
func (rb *RequestBuilder) Do() (*Response, error) {
	url := BuildURL(rb.url, "", rb.query)

	if rb.timeout > 0 {
		ctx, cancel := context.WithTimeout(rb.ctx, rb.timeout)
		defer cancel()
		rb.ctx = ctx
	}

	switch rb.method {
	case http.MethodGet:
		return rb.client.Get(rb.ctx, url, rb.headers)
	case http.MethodPost:
		return rb.client.Post(rb.ctx, url, rb.body, rb.headers)
	case http.MethodPut:
		return rb.client.Put(rb.ctx, url, rb.body, rb.headers)
	case http.MethodDelete:
		return rb.client.Delete(rb.ctx, url, rb.headers)
	case http.MethodPatch:
		return rb.client.Patch(rb.ctx, url, rb.body, rb.headers)
	default:
		return nil, fmt.Errorf("method tidak didukung: %s", rb.method)
	}
}

// BuildURL builds URL with query parameters
func BuildURL(base, path string, query map[string]string) string {
	u := base
	if path != "" {
		u = strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
	}

	if len(query) == 0 {
		return u
	}

	values := url.Values{}
	for key, value := range query {
		values.Add(key, value)
	}

	if strings.Contains(u, "?") {
		return u + "&" + values.Encode()
	}
	return u + "?" + values.Encode()
}

// ParseQuery parses query string into map
func ParseQuery(query string) map[string]string {
	result := make(map[string]string)
	values, err := url.ParseQuery(query)
	if err != nil {
		return result
	}

	for key, vals := range values {
		if len(vals) > 0 {
			result[key] = vals[0]
		}
	}
	return result
}

// EncodeQuery encodes map into query string
func EncodeQuery(params map[string]string) string {
	values := url.Values{}
	for key, value := range params {
		values.Add(key, value)
	}
	return values.Encode()
}
