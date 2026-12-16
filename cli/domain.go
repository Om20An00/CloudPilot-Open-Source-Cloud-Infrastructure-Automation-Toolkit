package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/om20an00/cloudpilot/internal/output"
	linode "github.com/om20an00/cloudpilot/sdk"
)

func newDomainCmd(app *App, o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "domain",
		Aliases: []string{"domains"},
		Short:   "Manage DNS domains",
	}
	cmd.AddCommand(domainList(app, o), domainGet(app, o), domainCreate(app, o), domainDelete(app, o))
	return cmd
}

func domainList(app *App, o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all domains",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := app.session(o)
			if err != nil {
				return err
			}
			items, err := s.client.Domains.ListAll(cmd.Context())
			if err != nil {
				return err
			}
			if items == nil {
				items = []linode.Domain{}
			}
			rows := make([][]string, 0, len(items))
			for _, d := range items {
				rows = append(rows, []string{strconv.Itoa(d.ID), d.Domain, d.Type, output.Dash(d.Status), output.Dash(d.SOAEmail), joinOrDash(d.Tags)})
			}
			return render(cmd, s.format, items, []string{"ID", "DOMAIN", "TYPE", "STATUS", "SOA EMAIL", "TAGS"}, rows)
		},
	}
}

func domainGet(app *App, o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Show details of a domain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			s, err := app.session(o)
			if err != nil {
				return err
			}
			d, err := s.client.Domains.Get(cmd.Context(), id)
			if err != nil {
				return err
			}
			return renderKV(cmd, s.format, d, [][2]string{
				{"ID", strconv.Itoa(d.ID)},
				{"Domain", d.Domain},
				{"Type", d.Type},
				{"Status", output.Dash(d.Status)},
				{"SOA email", output.Dash(d.SOAEmail)},
				{"Description", output.Dash(d.Description)},
				{"TTL (sec)", strconv.Itoa(d.TTLSec)},
				{"Tags", joinOrDash(d.Tags)},
			})
		},
	}
}

func domainCreate(app *App, o *options) *cobra.Command {
	var req linode.CreateDomainRequest
	cmd := &cobra.Command{
		Use:     "create",
		Short:   "Create a domain",
		Example: "  cloudpilot domain create --domain example.com --soa-email admin@example.com",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := app.session(o)
			if err != nil {
				return err
			}
			d, err := s.client.Domains.Create(cmd.Context(), &req)
			if err != nil {
				return err
			}
			return renderKV(cmd, s.format, d, [][2]string{
				{"ID", strconv.Itoa(d.ID)}, {"Domain", d.Domain}, {"Type", d.Type}, {"Status", output.Dash(d.Status)},
			})
		},
	}
	f := cmd.Flags()
	f.StringVar(&req.Domain, "domain", "", "domain name (required)")
	f.StringVar(&req.Type, "type", "master", "zone type: master or slave")
	f.StringVar(&req.SOAEmail, "soa-email", "", "SOA email address (required for master zones)")
	f.StringVar(&req.Description, "description", "", "description")
	f.StringArrayVar(&req.Tags, "tag", nil, "tag to apply (repeatable)")
	f.IntVar(&req.TTLSec, "ttl", 0, "default TTL in seconds")
	_ = cmd.MarkFlagRequired("domain")
	return cmd
}

func domainDelete(app *App, o *options) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a domain (asks for confirmation)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			s, err := app.session(o)
			if err != nil {
				return err
			}
			d, err := s.client.Domains.Get(cmd.Context(), id)
			if err != nil {
				return err
			}
			if !confirm(cmd, fmt.Sprintf("Permanently delete domain %d (%s)?", d.ID, d.Domain), yes) {
				fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
				return nil
			}
			if err := s.client.Domains.Delete(cmd.Context(), id); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted domain %d\n", id)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return cmd
}
