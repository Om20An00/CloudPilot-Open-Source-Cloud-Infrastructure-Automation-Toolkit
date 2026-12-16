package linode

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func fastClient(url string, retries int) *Client {
	return NewClient("secret-token", WithBaseURL(url), WithRetry(retries, time.Millisecond, 5*time.Millisecond))
}

func TestAuthAndHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret-token" {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("User-Agent"); !strings.HasPrefix(got, "my-app/1.0 cloudpilot-sdk-go/") {
			t.Errorf("User-Agent = %q", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept = %q", got)
		}
		_, _ = w.Write([]byte(`{"uid":1,"username":"alice","email":"a@example.com"}`))
	}))
	defer srv.Close()

	c := NewClient("secret-token", WithBaseURL(srv.URL+"/"), WithUserAgent("my-app/1.0"))
	p, err := c.Profile.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p.Username != "alice" {
		t.Fatalf("username = %q", p.Username)
	}
}

func TestCreateInstanceSendsBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/linode/instances" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("Content-Type = %q", ct)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["region"] != "us-east" || body["type"] != "g6-nanode-1" || body["image"] != "linode/ubuntu22.04" {
			t.Errorf("body = %v", body)
		}
		if _, ok := body["label"]; ok {
			t.Errorf("empty label should be omitted: %v", body)
		}
		_, _ = w.Write([]byte(`{"id":42,"label":"linode42","region":"us-east","status":"provisioning","ipv4":["1.2.3.4"]}`))
	}))
	defer srv.Close()

	inst, err := fastClient(srv.URL, 0).Instances.Create(context.Background(), &CreateInstanceRequest{
		Region: "us-east", Type: "g6-nanode-1", Image: "linode/ubuntu22.04", RootPass: "x",
	})
	if err != nil {
		t.Fatal(err)
	}
	if inst.ID != 42 || inst.IPv4[0] != "1.2.3.4" {
		t.Fatalf("unexpected instance: %+v", inst)
	}
}

func TestRetriesTransientErrorsOnGET(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"errors":[{"reason":"try later"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":7,"label":"ok"}`))
	}))
	defer srv.Close()

	inst, err := fastClient(srv.URL, 4).Instances.Get(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if inst.Label != "ok" || atomic.LoadInt32(&calls) != 3 {
		t.Fatalf("label=%q calls=%d", inst.Label, calls)
	}
}

func TestDoesNotRetryPOSTOn5xx(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := fastClient(srv.URL, 4).Instances.Create(context.Background(), &CreateInstanceRequest{Region: "r", Type: "t"})
	if err == nil {
		t.Fatal("expected error")
	}
	if calls != 1 {
		t.Fatalf("POST was attempted %d times, want 1", calls)
	}
}

func TestRateLimitHonoursRetryAfterEvenForPOST(t *testing.T) {
	var calls int32
	var firstAt, secondAt time.Time
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch atomic.AddInt32(&calls, 1) {
		case 1:
			firstAt = time.Now()
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"errors":[{"reason":"Too many requests"}]}`))
		default:
			secondAt = time.Now()
			_, _ = w.Write([]byte(`{"id":1}`))
		}
	}))
	defer srv.Close()

	if _, err := fastClient(srv.URL, 2).Domains.Create(context.Background(), &CreateDomainRequest{Domain: "a.com"}); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
	if gap := secondAt.Sub(firstAt); gap < 900*time.Millisecond {
		t.Fatalf("retry happened after %v, want >= ~1s (Retry-After)", gap)
	}
}

func TestRetriesExhaustedReturnsAPIError(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"errors":[{"reason":"slow down"}]}`))
	}))
	defer srv.Close()

	_, err := fastClient(srv.URL, 2).Instances.Get(context.Background(), 1)
	if !IsRateLimited(err) {
		t.Fatalf("expected rate-limit error, got %v", err)
	}
	if calls != 3 {
		t.Fatalf("calls = %d, want 3 (1 + 2 retries)", calls)
	}
}

func TestStructuredErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/linode/instances/1":
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"errors":[{"reason":"Not found"}]}`))
		case "/linode/instances":
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"errors":[{"field":"region","reason":"region is required"},{"field":"type","reason":"type is required"}]}`))
		default:
			w.WriteHeader(401)
			_, _ = w.Write([]byte(`not json`))
		}
	}))
	defer srv.Close()
	c := fastClient(srv.URL, 0)
	ctx := context.Background()

	_, err := c.Instances.Get(ctx, 1)
	if !IsNotFound(err) || IsUnauthorized(err) {
		t.Fatalf("want not-found, got %v", err)
	}

	_, err = c.Instances.Create(ctx, &CreateInstanceRequest{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !IsValidation(err) {
		t.Fatalf("want APIError validation, got %v", err)
	}
	if len(apiErr.Errors) != 2 || apiErr.Errors[0].Field != "region" {
		t.Fatalf("errors = %+v", apiErr.Errors)
	}
	if !strings.Contains(err.Error(), "region: region is required") {
		t.Fatalf("message = %q", err.Error())
	}

	_, err = c.Domains.Get(ctx, 5)
	if !IsUnauthorized(err) || !strings.Contains(err.Error(), "not json") {
		t.Fatalf("want 401 with raw body, got %v", err)
	}
}

func TestContextCancellationStopsRetries(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := fastClient(srv.URL, 5).Instances.Get(ctx, 1)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want deadline exceeded, got %v", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("did not stop promptly on context cancellation")
	}
}

func TestNetworkErrorRetriedForGETOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close() // connection refused from now on

	c := fastClient(url, 2)
	if _, err := c.Instances.Get(context.Background(), 1); err == nil {
		t.Fatal("expected network error")
	}
	if _, err := c.Instances.Create(context.Background(), &CreateInstanceRequest{}); err == nil {
		t.Fatal("expected network error")
	}
}

func TestBackoffGrowsAndIsCapped(t *testing.T) {
	c := NewClient("t", WithRetry(5, 100*time.Millisecond, 800*time.Millisecond))
	for attempt, max := range []time.Duration{100, 200, 400, 800, 800, 800} {
		max *= time.Millisecond
		for i := 0; i < 50; i++ {
			d := c.backoff(attempt, 0)
			if d < max/2 || d > max {
				t.Fatalf("attempt %d: backoff %v outside [%v, %v]", attempt, d, max/2, max)
			}
		}
	}
	if d := c.backoff(0, 3*time.Second); d != 3*time.Second {
		t.Fatalf("Retry-After ignored: %v", d)
	}
	if d := c.backoff(0, time.Hour); d != maxRetryAfter {
		t.Fatalf("Retry-After not capped: %v", d)
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := map[string]time.Duration{
		"":                              0,
		"5":                             5 * time.Second,
		"-3":                            0,
		"garbage":                       0,
		"Thu, 01 Jan 2026 00:00:10 GMT": 10 * time.Second,
		"Wed, 31 Dec 2025 00:00:00 GMT": 0,
	}
	for in, want := range cases {
		if got := parseRetryAfter(in, now); got != want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestPaginationWalksAllPages(t *testing.T) {
	var requests []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.URL.RawQuery)
		page := r.URL.Query().Get("page")
		resp := map[string]any{"pages": 3, "results": 5}
		switch page {
		case "1":
			resp["page"], resp["data"] = 1, []map[string]any{{"id": 1}, {"id": 2}}
		case "2":
			resp["page"], resp["data"] = 2, []map[string]any{{"id": 3}, {"id": 4}}
		default:
			resp["page"], resp["data"] = 3, []map[string]any{{"id": 5}}
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	all, err := fastClient(srv.URL, 0).Instances.ListAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 5 || all[4].ID != 5 {
		t.Fatalf("got %+v", all)
	}
	if len(requests) != 3 || !strings.Contains(requests[0], "page=1") || !strings.Contains(requests[0], "page_size=100") {
		t.Fatalf("requests = %v", requests)
	}
}

func TestListSinglePage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") != "2" || r.URL.Query().Get("page_size") != "25" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"data":[{"id":9}],"page":2,"pages":3,"results":60}`))
	}))
	defer srv.Close()
	p, err := fastClient(srv.URL, 0).Instances.List(context.Background(), &ListOptions{Page: 2, PageSize: 25})
	if err != nil {
		t.Fatal(err)
	}
	if !p.HasNext() || p.Results != 60 || p.Data[0].ID != 9 {
		t.Fatalf("page = %+v", p)
	}
}

func TestWaitForStatus(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status := "provisioning"
		if atomic.AddInt32(&calls, 1) >= 3 {
			status = "running"
		}
		_, _ = w.Write([]byte(`{"id":1,"status":"` + status + `"}`))
	}))
	defer srv.Close()
	c := fastClient(srv.URL, 0)

	inst, err := c.Instances.WaitForStatus(context.Background(), 1, InstanceStatusRunning, 5*time.Second, 5*time.Millisecond)
	if err != nil || inst.Status != "running" || calls != 3 {
		t.Fatalf("inst=%+v err=%v calls=%d", inst, err, calls)
	}

	_, err = c.Instances.WaitForStatus(context.Background(), 1, "offline", 50*time.Millisecond, 10*time.Millisecond)
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("want ErrTimeout, got %v", err)
	}
}
