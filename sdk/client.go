package linode

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the production Akamai Cloud (Linode) API endpoint.
	DefaultBaseURL = "https://api.linode.com/v4"
	// Version is the SDK version, sent in the User-Agent header.
	Version = "0.1.0"

	maxResponseBytes = 16 << 20
	maxRetryAfter    = 2 * time.Minute
)

// Client is a Linode API client. Create one with NewClient. A Client is safe
// for concurrent use by multiple goroutines.
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
	userAgent  string

	maxRetries   int
	retryWaitMin time.Duration
	retryWaitMax time.Duration

	// Services.
	Instances *InstancesService
	Domains   *DomainsService
	Volumes   *VolumesService
	Profile   *ProfileService
}

// Option customises a Client.
type Option func(*Client)

// WithBaseURL overrides the API endpoint (useful for tests and mock servers).
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithHTTPClient supplies a custom *http.Client (proxy, TLS, tracing, ...).
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.httpClient = h
		}
	}
}

// WithUserAgent appends a product token to the User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if ua != "" {
			c.userAgent = ua + " " + c.userAgent
		}
	}
}

// WithRetry configures retry behaviour. maxRetries is the number of retries
// after the first attempt (0 disables retries); waits grow exponentially from
// minWait up to maxWait.
func WithRetry(maxRetries int, minWait, maxWait time.Duration) Option {
	return func(c *Client) {
		c.maxRetries = maxRetries
		c.retryWaitMin = minWait
		c.retryWaitMax = maxWait
	}
}

// NewClient returns a Client authenticated with the given personal access token.
func NewClient(token string, opts ...Option) *Client {
	c := &Client{
		baseURL:      DefaultBaseURL,
		token:        token,
		httpClient:   &http.Client{Timeout: 30 * time.Second},
		userAgent:    "cloudpilot-sdk-go/" + Version,
		maxRetries:   4,
		retryWaitMin: 500 * time.Millisecond,
		retryWaitMax: 15 * time.Second,
	}
	for _, o := range opts {
		o(c)
	}
	c.Instances = &InstancesService{client: c}
	c.Domains = &DomainsService{client: c}
	c.Volumes = &VolumesService{client: c}
	c.Profile = &ProfileService{client: c}
	return c
}

// BaseURL returns the API endpoint in use.
func (c *Client) BaseURL() string { return c.baseURL }

// do performs an API request, retrying transient failures, and decodes a JSON
// response into out (if non-nil).
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("linode: encoding request body: %w", err)
		}
		payload = b
	}
	endpoint := c.baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}

	var lastErr error
	for attempt := 0; ; attempt++ {
		var reqBody io.Reader
		if payload != nil {
			reqBody = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, endpoint, reqBody)
		if err != nil {
			return fmt.Errorf("linode: building request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.userAgent)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		var retryAfter time.Duration
		resp, err := c.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			lastErr = fmt.Errorf("linode: %s %s: %w", method, path, err)
			if !isIdempotent(method) {
				// The request may have reached the server; do not replay it.
				return lastErr
			}
		} else {
			data, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
			_ = resp.Body.Close()
			switch {
			case readErr != nil:
				if ctx.Err() != nil {
					return ctx.Err()
				}
				lastErr = fmt.Errorf("linode: reading response: %w", readErr)
				if !isIdempotent(method) {
					return lastErr
				}
			case resp.StatusCode >= 200 && resp.StatusCode < 300:
				if out == nil || len(bytes.TrimSpace(data)) == 0 {
					return nil
				}
				if err := json.Unmarshal(data, out); err != nil {
					return fmt.Errorf("linode: decoding response: %w", err)
				}
				return nil
			default:
				apiErr := newAPIError(method, path, resp.StatusCode, resp.Header, data)
				if !shouldRetry(method, resp.StatusCode) {
					return apiErr
				}
				lastErr = apiErr
				retryAfter = apiErr.RetryAfter
			}
		}

		if attempt >= c.maxRetries {
			return lastErr
		}
		if err := sleep(ctx, c.backoff(attempt, retryAfter)); err != nil {
			return err
		}
	}
}

func isIdempotent(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete, http.MethodOptions:
		return true
	}
	return false
}

// shouldRetry decides whether a response status is worth retrying. A 429 is
// always safe (the server rejected the request); 5xx are only retried for
// idempotent methods so a POST is never executed twice.
func shouldRetry(method string, status int) bool {
	if status == http.StatusTooManyRequests {
		return true
	}
	switch status {
	case http.StatusInternalServerError, http.StatusBadGateway,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return isIdempotent(method)
	}
	return false
}

// backoff returns the wait before the next attempt: exponential with "equal
// jitter", or the server-provided Retry-After when present.
func (c *Client) backoff(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		if retryAfter > maxRetryAfter {
			retryAfter = maxRetryAfter
		}
		return retryAfter
	}
	d := c.retryWaitMin << uint(attempt)
	if d <= 0 || d > c.retryWaitMax {
		d = c.retryWaitMax
	}
	if d <= 1 {
		return d
	}
	half := d / 2
	return half + time.Duration(rand.Int63n(int64(half)+1))
}

func parseRetryAfter(v string, now time.Time) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := t.Sub(now); d > 0 {
			return d
		}
	}
	return 0
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// ErrTimeout is returned by the Wait* helpers when the deadline passes.
var ErrTimeout = errors.New("linode: timed out waiting for resource")
