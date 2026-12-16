package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/om20an00/cloudpilot/internal/config"
	"github.com/om20an00/cloudpilot/internal/output"
)

func newConfigureCmd(app *App, o *options) *cobra.Command {
	var skipVerify bool
	cmd := &cobra.Command{
		Use:   "configure",
		Short: "Save your API token and defaults to the config file",
		Long: `Interactively store your API token, API URL and default output format.
Values passed with --token, --api-url and --output skip the matching prompt, so
the command can also be used non-interactively. The token is verified against
the API before anything is saved (disable with --skip-verify).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := app.configFilePath(o)
			if err != nil {
				return err
			}
			file, err := config.Load(path)
			if err != nil {
				return err
			}
			in := bufio.NewReader(cmd.InOrStdin())
			stdinFile, _ := cmd.InOrStdin().(*os.File)

			ask := func(label, def string) (string, error) {
				if def != "" {
					fmt.Fprintf(cmd.ErrOrStderr(), "%s [%s]: ", label, def)
				} else {
					fmt.Fprintf(cmd.ErrOrStderr(), "%s: ", label)
				}
				line, _ := in.ReadString('\n')
				if v := strings.TrimSpace(line); v != "" {
					return v, nil
				}
				return def, nil
			}

			token := o.token
			if token == "" {
				hint := ""
				if file.Token != "" {
					hint = " [Enter to keep current]"
				}
				if stdinFile != nil && term.IsTerminal(int(stdinFile.Fd())) {
					fmt.Fprintf(cmd.ErrOrStderr(), "API token (input hidden)%s: ", hint)
					b, err := term.ReadPassword(int(stdinFile.Fd()))
					fmt.Fprintln(cmd.ErrOrStderr())
					if err != nil {
						return fmt.Errorf("reading token: %w", err)
					}
					token = strings.TrimSpace(string(b))
				} else {
					token, err = ask("API token"+hint, "")
					if err != nil {
						return err
					}
				}
				if token == "" {
					token = file.Token
				}
			}
			if token == "" {
				return errNoToken
			}

			apiURL := o.apiURL
			if apiURL == "" {
				def := firstNonEmpty(file.APIURL, config.DefaultAPIURL)
				if apiURL, err = ask("API URL", def); err != nil {
					return err
				}
			}
			outFmt := o.output
			if outFmt == "" {
				def := firstNonEmpty(file.Output, config.DefaultOutput)
				if outFmt, err = ask("Default output (table/json)", def); err != nil {
					return err
				}
			}
			if _, err := output.ParseFormat(outFmt); err != nil {
				return err
			}

			if !skipVerify {
				client := app.newClient(config.Resolved{Token: token, APIURL: apiURL, Output: outFmt})
				profile, err := client.Profile.Get(cmd.Context())
				if err != nil {
					return fmt.Errorf("could not verify token (nothing was saved; use --skip-verify to save anyway): %w", err)
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Authenticated as %s\n", profile.Username)
			}

			if err := config.Save(path, &config.File{Token: token, APIURL: apiURL, Output: outFmt}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Configuration saved to %s\n", path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&skipVerify, "skip-verify", false, "save the configuration without verifying the token")
	return cmd
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
