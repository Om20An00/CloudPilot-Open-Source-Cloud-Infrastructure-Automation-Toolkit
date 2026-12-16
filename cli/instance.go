package cli

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/om20an00/cloudpilot/internal/output"
	"github.com/om20an00/cloudpilot/internal/password"
	linode "github.com/om20an00/cloudpilot/sdk"
)

func newInstanceCmd(app *App, o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "instance",
		Aliases: []string{"instances", "linode"},
		Short:   "Manage compute instances",
	}
	cmd.AddCommand(
		instanceList(app, o),
		instanceGet(app, o),
		instanceCreate(app, o),
		instanceUpdate(app, o),
		instanceDelete(app, o),
		instancePower(app, o, "boot", "Power an instance on", (*linode.InstancesService).Boot),
		instancePower(app, o, "reboot", "Restart an instance", (*linode.InstancesService).Reboot),
		instancePower(app, o, "shutdown", "Power an instance off", (*linode.InstancesService).Shutdown),
	)
	return cmd
}

func instanceRow(i linode.Instance) []string {
	ip := ""
	if len(i.IPv4) > 0 {
		ip = i.IPv4[0]
	}
	return []string{strconv.Itoa(i.ID), output.Dash(i.Label), output.Dash(i.Status), i.Region, i.Type, output.Dash(ip), joinOrDash(i.Tags)}
}

var instanceHeaders = []string{"ID", "LABEL", "STATUS", "REGION", "TYPE", "IPV4", "TAGS"}

func printInstance(cmd *cobra.Command, f output.Format, i *linode.Instance) error {
	return renderKV(cmd, f, i, [][2]string{
		{"ID", strconv.Itoa(i.ID)},
		{"Label", i.Label},
		{"Status", i.Status},
		{"Region", i.Region},
		{"Type", i.Type},
		{"Image", output.Dash(i.Image)},
		{"IPv4", joinOrDash(i.IPv4)},
		{"IPv6", output.Dash(i.IPv6)},
		{"Tags", joinOrDash(i.Tags)},
		{"vCPUs", strconv.Itoa(i.Specs.VCPUs)},
		{"Memory (MB)", strconv.Itoa(i.Specs.Memory)},
		{"Disk (MB)", strconv.Itoa(i.Specs.Disk)},
		{"Created", output.Dash(i.Created)},
	})
}

func instanceList(app *App, o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all instances",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := app.session(o)
			if err != nil {
				return err
			}
			items, err := s.client.Instances.ListAll(cmd.Context())
			if err != nil {
				return err
			}
			if items == nil {
				items = []linode.Instance{}
			}
			rows := make([][]string, 0, len(items))
			for _, i := range items {
				rows = append(rows, instanceRow(i))
			}
			return render(cmd, s.format, items, instanceHeaders, rows)
		},
	}
}

func instanceGet(app *App, o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Show details of an instance",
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
			inst, err := s.client.Instances.Get(cmd.Context(), id)
			if err != nil {
				return err
			}
			return printInstance(cmd, s.format, inst)
		},
	}
}

func instanceCreate(app *App, o *options) *cobra.Command {
	var (
		label, region, typ, image, rootPass string
		keys, tags                          []string
		wait                                bool
		waitTimeout                         time.Duration
	)
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an instance",
		Example: `  cloudpilot instance create --region us-east --type g6-nanode-1 \
      --image linode/ubuntu22.04 --label web-1 --tag prod --wait`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := app.session(o)
			if err != nil {
				return err
			}
			if image != "" && rootPass == "" {
				if rootPass, err = password.Generate(24); err != nil {
					return err
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Generated root password (shown once, save it now): %s\n", rootPass)
			}
			inst, err := s.client.Instances.Create(cmd.Context(), &linode.CreateInstanceRequest{
				Region: region, Type: typ, Label: label, Image: image,
				RootPass: rootPass, AuthorizedKeys: keys, Tags: tags,
			})
			if err != nil {
				return err
			}
			if wait {
				fmt.Fprintf(cmd.ErrOrStderr(), "Waiting for instance %d to be running...\n", inst.ID)
				if inst, err = s.client.Instances.WaitForStatus(cmd.Context(), inst.ID, linode.InstanceStatusRunning, waitTimeout, 3*time.Second); err != nil {
					return err
				}
			}
			return printInstance(cmd, s.format, inst)
		},
	}
	f := cmd.Flags()
	f.StringVar(&label, "label", "", "instance label (generated if omitted)")
	f.StringVar(&region, "region", "", "region ID, e.g. us-east (required)")
	f.StringVar(&typ, "type", "", "plan type, e.g. g6-nanode-1 (required)")
	f.StringVar(&image, "image", "", "image ID, e.g. linode/ubuntu22.04")
	f.StringVar(&rootPass, "root-pass", "", "root password (generated and printed if an image is set and this is empty)")
	f.StringArrayVar(&keys, "authorized-key", nil, "SSH public key to install (repeatable)")
	f.StringArrayVar(&tags, "tag", nil, "tag to apply (repeatable)")
	f.BoolVar(&wait, "wait", false, "wait until the instance is running")
	f.DurationVar(&waitTimeout, "wait-timeout", 10*time.Minute, "maximum time to wait with --wait")
	_ = cmd.MarkFlagRequired("region")
	_ = cmd.MarkFlagRequired("type")
	return cmd
}

func instanceUpdate(app *App, o *options) *cobra.Command {
	var (
		label     string
		tags      []string
		clearTags bool
	)
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update an instance's label or tags",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseID(args[0])
			if err != nil {
				return err
			}
			req := &linode.UpdateInstanceRequest{Label: label}
			if clearTags || cmd.Flags().Changed("tag") {
				t := tags
				if clearTags || t == nil {
					t = []string{}
				}
				req.Tags = &t
			}
			if req.Label == "" && req.Tags == nil {
				return fmt.Errorf("nothing to update: pass --label, --tag or --clear-tags")
			}
			s, err := app.session(o)
			if err != nil {
				return err
			}
			inst, err := s.client.Instances.Update(cmd.Context(), id, req)
			if err != nil {
				return err
			}
			return printInstance(cmd, s.format, inst)
		},
	}
	cmd.Flags().StringVar(&label, "label", "", "new label")
	cmd.Flags().StringArrayVar(&tags, "tag", nil, "replace tags with these (repeatable)")
	cmd.Flags().BoolVar(&clearTags, "clear-tags", false, "remove all tags")
	return cmd
}

func instanceDelete(app *App, o *options) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete an instance (asks for confirmation)",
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
			inst, err := s.client.Instances.Get(cmd.Context(), id)
			if err != nil {
				return err
			}
			if !confirm(cmd, fmt.Sprintf("Permanently delete instance %d (%s)?", inst.ID, inst.Label), yes) {
				fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
				return nil
			}
			if err := s.client.Instances.Delete(cmd.Context(), id); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted instance %d\n", id)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return cmd
}

func instancePower(app *App, o *options, name, short string, action func(*linode.InstancesService, context.Context, int) error) *cobra.Command {
	return &cobra.Command{
		Use:   name + " <id>",
		Short: short,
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
			if err := action(s.client.Instances, cmd.Context(), id); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Requested %s for instance %d\n", name, id)
			return nil
		},
	}
}
