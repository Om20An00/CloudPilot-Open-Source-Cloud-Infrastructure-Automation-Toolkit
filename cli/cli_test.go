package cli

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/om20an00/cloudpilot/internal/mockserver"
)

type harness struct {
	t      *testing.T
	apiURL string
	cfg    string
	env    map[string]string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	srv := httptest.NewServer(mockserver.New(mockserver.Options{Token: "test-token"}))
	t.Cleanup(srv.Close)
	return &harness{
		t:      t,
		apiURL: srv.URL + "/v4",
		cfg:    filepath.Join(t.TempDir(), "config.json"),
		env:    map[string]string{},
	}
}

// run executes the CLI and returns stdout, stderr and the error.
func (h *harness) run(stdin string, args ...string) (string, string, error) {
	h.t.Helper()
	var out, errb bytes.Buffer
	app := &App{
		In: strings.NewReader(stdin), Out: &out, Err: &errb,
		Getenv: func(k string) string { return h.env[k] },
	}
	cmd := NewRootCmd(app, "test")
	cmd.SetArgs(append([]string{"--config", h.cfg}, args...))
	err := cmd.Execute()
	return out.String(), errb.String(), err
}

func (h *harness) auth() []string { return []string{"--token", "test-token", "--api-url", h.apiURL} }

func (h *harness) must(stdin string, args ...string) string {
	h.t.Helper()
	out, errOut, err := h.run(stdin, args...)
	if err != nil {
		h.t.Fatalf("cloudpilot %v failed: %v\nstderr: %s", args, err, errOut)
	}
	return out
}

func TestNoTokenGivesHelpfulError(t *testing.T) {
	h := newHarness(t)
	_, _, err := h.run("", "instance", "list")
	if err == nil || !strings.Contains(err.Error(), "cloudpilot configure") {
		t.Fatalf("err = %v", err)
	}
}

func TestInstanceLifecycleJSONAndTable(t *testing.T) {
	h := newHarness(t)
	a := h.auth()

	// create (JSON) with generated password
	out, stderr, err := h.run("", append([]string{"instance", "create", "--region", "us-east", "--type", "g6-nanode-1",
		"--image", "linode/ubuntu22.04", "--label", "web-1", "--tag", "prod", "--tag", "blue", "-o", "json"}, a...)...)
	if err != nil {
		t.Fatalf("create: %v (%s)", err, stderr)
	}
	if !strings.Contains(stderr, "Generated root password") {
		t.Fatalf("expected generated password notice on stderr, got %q", stderr)
	}
	var created struct {
		ID     int      `json:"id"`
		Label  string   `json:"label"`
		Status string   `json:"status"`
		Tags   []string `json:"tags"`
	}
	if err := json.Unmarshal([]byte(out), &created); err != nil {
		t.Fatalf("stdout is not clean JSON: %v\n%s", err, out)
	}
	if created.Label != "web-1" || len(created.Tags) != 2 || created.ID == 0 {
		t.Fatalf("created = %+v", created)
	}
	id := itoa(created.ID)

	// list (table)
	table := h.must("", append([]string{"instance", "list"}, a...)...)
	for _, want := range []string{"ID", "LABEL", "STATUS", "web-1", "us-east", "g6-nanode-1", "prod,blue"} {
		if !strings.Contains(table, want) {
			t.Errorf("table missing %q:\n%s", want, table)
		}
	}

	// get (key/value)
	got := h.must("", append([]string{"instance", "get", id}, a...)...)
	if !strings.Contains(got, "Label:") || !strings.Contains(got, "web-1") || !strings.Contains(got, "vCPUs:") {
		t.Errorf("get output:\n%s", got)
	}

	// update
	upd := h.must("", append([]string{"instance", "update", id, "--label", "web-renamed", "--clear-tags", "-o", "json"}, a...)...)
	if !strings.Contains(upd, `"web-renamed"`) || strings.Contains(upd, `"prod"`) {
		t.Errorf("update output:\n%s", upd)
	}
	if _, _, err := h.run("", append([]string{"instance", "update", id}, a...)...); err == nil {
		t.Error("update without flags should fail")
	}

	// power
	if out := h.must("", append([]string{"instance", "shutdown", id}, a...)...); !strings.Contains(out, "shutdown") {
		t.Errorf("shutdown: %s", out)
	}
	if out := h.must("", append([]string{"instance", "get", id}, a...)...); !strings.Contains(out, "offline") {
		t.Errorf("expected offline:\n%s", out)
	}

	// delete: decline, then confirm
	_, errOut, err := h.run("n\n", append([]string{"instance", "delete", id}, a...)...)
	if err != nil || !strings.Contains(errOut, "Aborted") || !strings.Contains(errOut, "web-renamed") {
		t.Fatalf("declined delete: err=%v stderr=%q", err, errOut)
	}
	if out := h.must("", append([]string{"instance", "list", "-o", "json"}, a...)...); !strings.Contains(out, "web-renamed") {
		t.Fatal("instance should still exist after declining")
	}
	if out := h.must("yes\n", append([]string{"instance", "delete", id}, a...)...); !strings.Contains(out, "Deleted instance") {
		t.Fatalf("delete output: %s", out)
	}
	if out := h.must("", append([]string{"instance", "list", "-o", "json"}, a...)...); strings.TrimSpace(out) != "[]" {
		t.Fatalf("expected empty JSON array, got %q", out)
	}

	// --yes skips the prompt; deleting a missing instance is an error
	if _, _, err := h.run("", append([]string{"instance", "delete", id, "--yes"}, a...)...); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("want 404 error, got %v", err)
	}
}

func TestInstanceCreateValidation(t *testing.T) {
	h := newHarness(t)
	a := h.auth()
	_, _, err := h.run("", append([]string{"instance", "create", "--type", "g6-nanode-1"}, a...)...)
	if err == nil || !strings.Contains(err.Error(), "region") {
		t.Fatalf("missing --region should fail, got %v", err)
	}
	_, _, err = h.run("", append([]string{"instance", "create", "--region", "mars", "--type", "g6-nanode-1"}, a...)...)
	if err == nil || !strings.Contains(err.Error(), "region is not valid") {
		t.Fatalf("API validation error should surface, got %v", err)
	}
	if _, _, err := h.run("", append([]string{"instance", "get", "abc"}, a...)...); err == nil || !strings.Contains(err.Error(), "invalid ID") {
		t.Fatalf("bad id: %v", err)
	}
}

func TestDomainAndVolumeCommands(t *testing.T) {
	h := newHarness(t)
	a := h.auth()

	h.must("", append([]string{"domain", "create", "--domain", "example.com", "--soa-email", "admin@example.com", "--tag", "dns"}, a...)...)
	list := h.must("", append([]string{"domain", "list"}, a...)...)
	if !strings.Contains(list, "example.com") || !strings.Contains(list, "master") {
		t.Fatalf("domain list:\n%s", list)
	}
	var domains []struct{ ID int }
	_ = json.Unmarshal([]byte(h.must("", append([]string{"domain", "list", "-o", "json"}, a...)...)), &domains)
	if len(domains) != 1 {
		t.Fatalf("domains = %+v", domains)
	}
	did := itoa(domains[0].ID)
	if out := h.must("", append([]string{"domain", "get", did}, a...)...); !strings.Contains(out, "admin@example.com") {
		t.Fatalf("domain get:\n%s", out)
	}
	h.must("y\n", append([]string{"domain", "delete", did}, a...)...)

	h.must("", append([]string{"volume", "create", "--label", "data", "--region", "us-east", "--size", "30"}, a...)...)
	if out := h.must("", append([]string{"volume", "list"}, a...)...); !strings.Contains(out, "data") || !strings.Contains(out, "30") {
		t.Fatalf("volume list:\n%s", out)
	}
	var vols []struct{ ID int }
	_ = json.Unmarshal([]byte(h.must("", append([]string{"volume", "list", "-o", "json"}, a...)...)), &vols)
	h.must("", append([]string{"volume", "delete", itoa(vols[0].ID), "-y"}, a...)...)
}

func TestConfigureSavesAndIsUsed(t *testing.T) {
	h := newHarness(t)

	// Wrong token is rejected and nothing is saved.
	_, _, err := h.run("", "configure", "--token", "wrong", "--api-url", h.apiURL, "--output", "table")
	if err == nil || !strings.Contains(err.Error(), "could not verify token") {
		t.Fatalf("want verification failure, got %v", err)
	}
	if _, statErr := os.Stat(h.cfg); !os.IsNotExist(statErr) {
		t.Fatal("config must not be written when verification fails")
	}

	// Interactive prompts (token, URL, output) via stdin.
	out, errOut, err := h.run("test-token\n"+h.apiURL+"\njson\n", "configure")
	if err != nil {
		t.Fatalf("configure: %v (%s)", err, errOut)
	}
	if !strings.Contains(out, "Configuration saved") || !strings.Contains(errOut, "Authenticated as demo-user") {
		t.Fatalf("out=%q err=%q", out, errOut)
	}
	if info, _ := os.Stat(h.cfg); info == nil {
		t.Fatal("config not written")
	}

	// Subsequent commands need no flags and honour the saved json default.
	list := h.must("", "instance", "list")
	if strings.TrimSpace(list) != "[]" {
		t.Fatalf("expected JSON from saved default output, got %q", list)
	}
}

func TestEnvironmentVariables(t *testing.T) {
	h := newHarness(t)
	h.env["CLOUDPILOT_TOKEN"] = "test-token"
	h.env["CLOUDPILOT_API_URL"] = h.apiURL
	h.env["CLOUDPILOT_OUTPUT"] = "json"
	if out := h.must("", "domain", "list"); strings.TrimSpace(out) != "[]" {
		t.Fatalf("out = %q", out)
	}
	// flag beats env
	if _, _, err := h.run("", "domain", "list", "--token", "bad"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("flag should override env token; err = %v", err)
	}
}

func TestBadOutputFormatAndVersion(t *testing.T) {
	h := newHarness(t)
	if _, _, err := h.run("", append([]string{"instance", "list", "-o", "yaml"}, h.auth()...)...); err == nil || !strings.Contains(err.Error(), "unsupported output format") {
		t.Fatalf("err = %v", err)
	}
	if out := h.must("", "version"); !strings.Contains(out, "cloudpilot test") {
		t.Fatalf("version = %q", out)
	}
}

func itoa(i int) string {
	b, _ := json.Marshal(i)
	return string(b)
}
