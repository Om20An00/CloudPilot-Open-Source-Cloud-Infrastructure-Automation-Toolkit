// Package cli implements the cloudpilot command-line interface using Cobra.
package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/om20an00/cloudpilot/internal/config"
	"github.com/om20an00/cloudpilot/internal/output"
	linode "github.com/om20an00/cloudpilot/sdk"
)

// App holds the process-level dependencies of the CLI so that commands can be
// exercised in tests with fake streams and environments.
type App struct {
	In     io.Reader
	Out    io.Writer
	Err    io.Writer
	Getenv func(string) string
	// HTTPClient, when set, is used for API calls (tests / proxies).
	HTTPClient *http.Client
}

// NewApp returns an App wired to the real process streams.
func NewApp() *App {
	return &App{In: os.Stdin, Out: os.Stdout, Err: os.Stderr, Getenv: os.Getenv}
}

type options struct {
	token      string
	apiURL     string
	output     string
	configPath string
}

// NewRootCmd builds the full command tree.
func NewRootCmd(app *App, version string) *cobra.Command {
	o := &options{}
	root := &cobra.Command{
		Use:   "cloudpilot",
		Short: "Manage Akamai Cloud (Linode) infrastructure from the command line",
		Long: `CloudPilot is a developer toolkit for provisioning and managing cloud
infrastructure. This CLI is built on the CloudPilot Go SDK.

Configuration precedence: flags > environment variables > config file.
Environment: CLOUDPILOT_TOKEN (or LINODE_TOKEN), CLOUDPILOT_API_URL, CLOUDPILOT_OUTPUT.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetIn(app.In)
	root.SetOut(app.Out)
	root.SetErr(app.Err)

	pf := root.PersistentFlags()
	pf.StringVar(&o.token, "token", "", "API token (overrides env and config file)")
	pf.StringVar(&o.apiURL, "api-url", "", "API base URL (default "+config.DefaultAPIURL+")")
	pf.StringVarP(&o.output, "output", "o", "", "output format: table or json (default table)")
	pf.StringVar(&o.configPath, "config", "", "config file path (default: user config dir)")

	root.AddCommand(
		newConfigureCmd(app, o),
		newInstanceCmd(app, o),
		newDomainCmd(app, o),
		newVolumeCmd(app, o),
		newVersionCmd(version),
	)
	return root
}

// Execute runs the CLI against the real process environment and returns the exit code.
func Execute(ctx context.Context, version string) int {
	app := NewApp()
	root := NewRootCmd(app, version)
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(app.Err, "Error:", friendlyError(err))
		return 1
	}
	return 0
}

func friendlyError(err error) string {
	switch {
	case linode.IsUnauthorized(err):
		return err.Error() + "\nHint: check your API token (run 'cloudpilot configure')."
	case linode.IsRateLimited(err):
		return err.Error() + "\nHint: rate limit reached; retry in a moment."
	}
	return err.Error()
}

func newVersionCmd(version string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the CloudPilot version",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "cloudpilot %s (sdk %s)\n", version, linode.Version)
		},
	}
}

// ---- shared helpers ----

func (a *App) configFilePath(o *options) (string, error) {
	if o.configPath != "" {
		return o.configPath, nil
	}
	return config.Path(a.Getenv)
}

func (a *App) resolve(o *options) (config.Resolved, error) {
	path, err := a.configFilePath(o)
	if err != nil {
		return config.Resolved{}, err
	}
	file, err := config.Load(path)
	if err != nil {
		return config.Resolved{}, err
	}
	return config.Resolve(file, o.token, o.apiURL, o.output, a.Getenv), nil
}

// session bundles an authenticated client with the chosen output format.
type session struct {
	client *linode.Client
	format output.Format
}

var errNoToken = errors.New("no API token found: run 'cloudpilot configure', set CLOUDPILOT_TOKEN, or pass --token")

func (a *App) session(o *options) (*session, error) {
	r, err := a.resolve(o)
	if err != nil {
		return nil, err
	}
	format, err := output.ParseFormat(r.Output)
	if err != nil {
		return nil, err
	}
	if r.Token == "" {
		return nil, errNoToken
	}
	return &session{client: a.newClient(r), format: format}, nil
}

func (a *App) newClient(r config.Resolved) *linode.Client {
	opts := []linode.Option{linode.WithBaseURL(r.APIURL), linode.WithUserAgent("cloudpilot-cli")}
	if a.HTTPClient != nil {
		opts = append(opts, linode.WithHTTPClient(a.HTTPClient))
	}
	return linode.NewClient(r.Token, opts...)
}

func parseID(s string) (int, error) {
	id, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid ID %q: must be a positive integer", s)
	}
	return id, nil
}

// confirm asks a yes/no question on stderr. It returns true without asking
// when assumeYes is set. A closed stdin counts as "no".
func confirm(cmd *cobra.Command, prompt string, assumeYes bool) bool {
	if assumeYes {
		return true
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "%s [y/N]: ", prompt)
	line, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	ans := strings.ToLower(strings.TrimSpace(line))
	return ans == "y" || ans == "yes"
}

func render(cmd *cobra.Command, format output.Format, jsonValue any, headers []string, rows [][]string) error {
	if format == output.JSON {
		return output.WriteJSON(cmd.OutOrStdout(), jsonValue)
	}
	if len(rows) == 0 {
		fmt.Fprintln(cmd.ErrOrStderr(), "No results.")
		return nil
	}
	return output.WriteTable(cmd.OutOrStdout(), headers, rows)
}

func renderKV(cmd *cobra.Command, format output.Format, jsonValue any, pairs [][2]string) error {
	if format == output.JSON {
		return output.WriteJSON(cmd.OutOrStdout(), jsonValue)
	}
	return output.WriteKeyValue(cmd.OutOrStdout(), pairs)
}

func joinOrDash(items []string) string { return output.Dash(strings.Join(items, ",")) }
