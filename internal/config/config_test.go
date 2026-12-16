package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestResolvePrecedence(t *testing.T) {
	file := &File{Token: "file-tok", APIURL: "http://file", Output: "json"}

	r := Resolve(file, "", "", "", env(nil))
	if r.Token != "file-tok" || r.APIURL != "http://file" || r.Output != "json" {
		t.Fatalf("file only: %+v", r)
	}

	e := env(map[string]string{EnvToken: "env-tok", EnvAPIURL: "http://env", EnvOutput: "table"})
	r = Resolve(file, "", "", "", e)
	if r.Token != "env-tok" || r.APIURL != "http://env" || r.Output != "table" {
		t.Fatalf("env over file: %+v", r)
	}

	r = Resolve(file, "flag-tok", "http://flag", "json", e)
	if r.Token != "flag-tok" || r.APIURL != "http://flag" || r.Output != "json" {
		t.Fatalf("flag over env: %+v", r)
	}

	r = Resolve(nil, "", "", "", env(map[string]string{EnvLinode: "linode-tok"}))
	if r.Token != "linode-tok" || r.APIURL != DefaultAPIURL || r.Output != DefaultOutput {
		t.Fatalf("defaults / LINODE_TOKEN fallback: %+v", r)
	}
}

func TestSaveLoadRoundTripAndPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	if err := Save(path, &File{Token: "abc", APIURL: "http://x"}); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || got.Token != "abc" || got.APIURL != "http://x" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(path)
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("mode = %v, want 0600", info.Mode().Perm())
		}
	}
}

func TestLoadMissingAndInvalid(t *testing.T) {
	dir := t.TempDir()
	f, err := Load(filepath.Join(dir, "missing.json"))
	if err != nil || f.Token != "" {
		t.Fatalf("missing file should yield empty config: %+v %v", f, err)
	}
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte("{nope"), 0o600)
	if _, err := Load(bad); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestPathHonoursEnv(t *testing.T) {
	p, err := Path(env(map[string]string{EnvConfig: "/tmp/custom.json"}))
	if err != nil || p != "/tmp/custom.json" {
		t.Fatalf("got %q %v", p, err)
	}
}
