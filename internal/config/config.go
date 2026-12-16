// Package config loads and saves CloudPilot CLI settings and resolves the
// effective configuration from flags, environment variables and the config file.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// DefaultAPIURL is the production Linode API endpoint.
	DefaultAPIURL = "https://api.linode.com/v4"
	// DefaultOutput is the default output format.
	DefaultOutput = "table"

	EnvToken  = "CLOUDPILOT_TOKEN"
	EnvLinode = "LINODE_TOKEN"
	EnvAPIURL = "CLOUDPILOT_API_URL"
	EnvOutput = "CLOUDPILOT_OUTPUT"
	EnvConfig = "CLOUDPILOT_CONFIG"
)

// File is the persisted configuration.
type File struct {
	Token  string `json:"token,omitempty"`
	APIURL string `json:"api_url,omitempty"`
	Output string `json:"output,omitempty"`
}

// Resolved is the effective configuration after applying precedence rules.
type Resolved struct {
	Token  string
	APIURL string
	Output string
}

// Path returns the config file location: $CLOUDPILOT_CONFIG or
// <user config dir>/cloudpilot/config.json.
func Path(getenv func(string) string) (string, error) {
	if p := getenv(EnvConfig); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locating config directory: %w", err)
	}
	return filepath.Join(dir, "cloudpilot", "config.json"), nil
}

// Load reads the config file. A missing file yields an empty configuration.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &File{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	return &f, nil
}

// Save writes the config file with owner-only permissions (it holds a token).
func Save(path string, f *File) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	return os.Chmod(path, 0o600)
}

// Resolve applies precedence: flag > environment variable > config file > default.
func Resolve(file *File, flagToken, flagURL, flagOutput string, getenv func(string) string) Resolved {
	if file == nil {
		file = &File{}
	}
	first := func(vals ...string) string {
		for _, v := range vals {
			if strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
		return ""
	}
	r := Resolved{
		Token:  first(flagToken, getenv(EnvToken), getenv(EnvLinode), file.Token),
		APIURL: first(flagURL, getenv(EnvAPIURL), file.APIURL, DefaultAPIURL),
		Output: first(flagOutput, getenv(EnvOutput), file.Output, DefaultOutput),
	}
	return r
}
