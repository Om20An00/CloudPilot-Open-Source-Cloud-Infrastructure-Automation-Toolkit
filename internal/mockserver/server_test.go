package mockserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func do(t *testing.T, h http.Handler, method, path, token, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func TestAuth(t *testing.T) {
	h := New(Options{Token: "good"})
	if rec, _ := do(t, h, "GET", "/v4/profile", "", ""); rec.Code != 401 {
		t.Errorf("no token: %d", rec.Code)
	}
	if rec, _ := do(t, h, "GET", "/v4/profile", "bad", ""); rec.Code != 401 {
		t.Errorf("bad token: %d", rec.Code)
	}
	if rec, _ := do(t, h, "GET", "/v4/profile", "good", ""); rec.Code != 200 {
		t.Errorf("good token: %d", rec.Code)
	}
	if rec, _ := do(t, New(Options{}), "GET", "/v4/profile", "anything", ""); rec.Code != 200 {
		t.Errorf("any-token mode: %d", rec.Code)
	}
}

func TestUnknownRouteAndBadID(t *testing.T) {
	h := New(Options{})
	if rec, _ := do(t, h, "GET", "/v4/nope", "t", ""); rec.Code != 404 {
		t.Errorf("unknown route: %d", rec.Code)
	}
	if rec, _ := do(t, h, "GET", "/v4/linode/instances/abc", "t", ""); rec.Code != 404 {
		t.Errorf("bad id: %d", rec.Code)
	}
	if rec, _ := do(t, h, "POST", "/v4/linode/instances", "t", "{not json"); rec.Code != 400 {
		t.Errorf("bad json: %d", rec.Code)
	}
}

func TestProvisioningDelayAndUniqueLabels(t *testing.T) {
	h := New(Options{ProvisionDelay: 80 * time.Millisecond})
	_, inst := do(t, h, "POST", "/v4/linode/instances", "t", `{"region":"us-east","type":"g6-nanode-1","label":"dup"}`)
	if inst["status"] != "provisioning" {
		t.Fatalf("status = %v, want provisioning", inst["status"])
	}
	time.Sleep(120 * time.Millisecond)
	_, got := do(t, h, "GET", "/v4/linode/instances/"+jsonNum(inst["id"]), "t", "")
	if got["status"] != "running" {
		t.Fatalf("status = %v, want running", got["status"])
	}
	if rec, _ := do(t, h, "POST", "/v4/linode/instances", "t", `{"region":"us-east","type":"g6-nanode-1","label":"dup"}`); rec.Code != 400 {
		t.Errorf("duplicate label: %d", rec.Code)
	}
}

func TestPaginationBounds(t *testing.T) {
	h := New(Options{})
	for i := 0; i < 5; i++ {
		do(t, h, "POST", "/v4/volumes", "t", `{"label":"v`+string(rune('a'+i))+`","region":"us-east","size":10}`)
	}
	_, p := do(t, h, "GET", "/v4/volumes?page=3&page_size=2", "t", "")
	if p["pages"].(float64) != 3 || p["results"].(float64) != 5 || len(p["data"].([]any)) != 1 {
		t.Fatalf("page = %v", p)
	}
	_, p = do(t, h, "GET", "/v4/volumes?page=99&page_size=2", "t", "")
	if len(p["data"].([]any)) != 0 {
		t.Fatalf("out-of-range page should be empty: %v", p)
	}
}

func jsonNum(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
