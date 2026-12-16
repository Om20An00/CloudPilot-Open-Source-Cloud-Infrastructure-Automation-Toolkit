package linode

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// FieldError is a single error entry returned by the API.
type FieldError struct {
	Field  string `json:"field,omitempty"`
	Reason string `json:"reason"`
}

// APIError is returned for every non-2xx response from the API.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Errors     []FieldError
	// RetryAfter is populated from the Retry-After header (HTTP 429/503).
	RetryAfter time.Duration
	// Body holds the raw response body when it could not be parsed.
	Body string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	var parts []string
	for _, fe := range e.Errors {
		if fe.Field != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", fe.Field, fe.Reason))
		} else {
			parts = append(parts, fe.Reason)
		}
	}
	msg := strings.Join(parts, "; ")
	if msg == "" {
		msg = strings.TrimSpace(e.Body)
	}
	if msg == "" {
		msg = http.StatusText(e.StatusCode)
	}
	return fmt.Sprintf("linode: %s %s: %d %s", e.Method, e.Path, e.StatusCode, msg)
}

func newAPIError(method, path string, status int, header http.Header, body []byte) *APIError {
	e := &APIError{
		StatusCode: status,
		Method:     method,
		Path:       path,
		RetryAfter: parseRetryAfter(header.Get("Retry-After"), time.Now()),
	}
	var payload struct {
		Errors []FieldError `json:"errors"`
	}
	if err := json.Unmarshal(body, &payload); err == nil && len(payload.Errors) > 0 {
		e.Errors = payload.Errors
	} else {
		e.Body = string(body)
	}
	return e
}

func asAPIError(err error) (*APIError, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

// IsNotFound reports whether err is an API 404 error.
func IsNotFound(err error) bool {
	e, ok := asAPIError(err)
	return ok && e.StatusCode == http.StatusNotFound
}

// IsUnauthorized reports whether err is an API 401 or 403 error.
func IsUnauthorized(err error) bool {
	e, ok := asAPIError(err)
	return ok && (e.StatusCode == http.StatusUnauthorized || e.StatusCode == http.StatusForbidden)
}

// IsRateLimited reports whether err is an API 429 error.
func IsRateLimited(err error) bool {
	e, ok := asAPIError(err)
	return ok && e.StatusCode == http.StatusTooManyRequests
}

// IsValidation reports whether err is an API 400 (validation) error.
func IsValidation(err error) bool {
	e, ok := asAPIError(err)
	return ok && e.StatusCode == http.StatusBadRequest
}
