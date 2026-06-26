// Package garage provides an HTTP client for the Garage Admin API v2.
package garage

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultClientTimeout = 30 * time.Second
	defaultMaxRetries    = 3
	defaultMinWait       = 1 * time.Second
	defaultMaxWait       = 30 * time.Second
)

var (
	// ErrEmptyEndpoint is returned when the admin API endpoint is blank.
	ErrEmptyEndpoint = errors.New("endpoint must not be empty")
	// ErrEmptyToken is returned when the bearer token is blank.
	ErrEmptyToken = errors.New("token must not be empty")
	// ErrMaxRetriesExhausted is returned when all retry attempts fail.
	ErrMaxRetriesExhausted = errors.New("max retries exhausted")
)

// ClientOption configures optional Client behavior.
type ClientOption func(*clientConfig)

type clientConfig struct {
	timeout    time.Duration
	maxRetries int
	minWait    time.Duration
	maxWait    time.Duration
}

// WithTimeout sets the HTTP client timeout in seconds.
func WithTimeout(seconds int64) ClientOption {
	return func(c *clientConfig) {
		c.timeout = time.Duration(seconds) * time.Second
	}
}

// WithMaxRetries sets the maximum number of retry attempts.
func WithMaxRetries(n int) ClientOption {
	return func(c *clientConfig) {
		c.maxRetries = n
	}
}

// WithRetryWait sets the backoff bounds in seconds.
func WithRetryWait(minSeconds, maxSeconds int64) ClientOption {
	return func(c *clientConfig) {
		c.minWait = time.Duration(minSeconds) * time.Second
		c.maxWait = time.Duration(maxSeconds) * time.Second
	}
}

// Client is a thin HTTP client for the Garage Admin API v2.
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
	maxRetries int
	minWait    time.Duration
	maxWait    time.Duration
}

// NewClient creates a Client for the given admin API endpoint and bearer token.
func NewClient(endpoint, token string, opts ...ClientOption) (*Client, error) {
	cfg := &clientConfig{
		timeout:    defaultClientTimeout,
		maxRetries: defaultMaxRetries,
		minWait:    defaultMinWait,
		maxWait:    defaultMaxWait,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	endpoint = strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if endpoint == "" {
		return nil, ErrEmptyEndpoint
	}
	if token == "" {
		return nil, ErrEmptyToken
	}

	return &Client{
		baseURL: endpoint,
		token:   token,
		httpClient: &http.Client{
			Timeout: cfg.timeout,
		},
		maxRetries: cfg.maxRetries,
		minWait:    cfg.minWait,
		maxWait:    cfg.maxWait,
	}, nil
}

// APIError is returned for non-success HTTP responses.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Body       string
}

func (e *APIError) Error() string {
	if e.Body != "" {
		return fmt.Sprintf("garage API %s %s: status %d: %s", e.Method, e.Path, e.StatusCode, e.Body)
	}
	return fmt.Sprintf("garage API %s %s: status %d", e.Method, e.Path, e.StatusCode)
}

func (c *Client) doOnce(ctx context.Context, method, path string, query url.Values, body any, out any) (int, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return 0, fmt.Errorf("marshaling request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return 0, fmt.Errorf("parsing URL: %w", err)
	}
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return 0, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, &APIError{
			StatusCode: resp.StatusCode,
			Method:     method,
			Path:       path,
			Body:       strings.TrimSpace(string(respBody)),
		}
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return resp.StatusCode, fmt.Errorf("decoding response: %w", err)
		}
	}

	return resp.StatusCode, nil
}

func isRetryableStatus(status int) bool {
	switch status {
	case http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	msg := err.Error()
	for _, pattern := range []string{
		"connection reset",
		"connection refused",
		"no such host",
		"i/o timeout",
		"EOF",
	} {
		if strings.Contains(msg, pattern) {
			return true
		}
	}
	return false
}

func (c *Client) backoff(attempt int) time.Duration {
	exp := c.minWait
	for i := 0; i < attempt; i++ {
		exp *= 2
		if exp > c.maxWait {
			exp = c.maxWait
			break
		}
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(exp)))
	if err != nil {
		return exp
	}
	return time.Duration(n.Int64())
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, out any) error {
	var lastStatus int
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		lastStatus, lastErr = c.doOnce(ctx, method, path, query, body, out)

		if lastErr == nil {
			return nil
		}

		retry := false
		if apiErr, ok := lastErr.(*APIError); ok {
			retry = isRetryableStatus(apiErr.StatusCode)
		} else {
			retry = isRetryableError(lastErr)
		}

		if !retry || attempt >= c.maxRetries {
			return lastErr
		}

		wait := c.backoff(attempt)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}

	if lastErr != nil {
		return fmt.Errorf("max retries (%d) exhausted: %w", c.maxRetries, lastErr)
	}
	return fmt.Errorf("%w (limit %d, last status %d)", ErrMaxRetriesExhausted, c.maxRetries, lastStatus)
}
