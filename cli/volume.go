package cli

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/om20an00/cloudpilot/internal/output"
	linode "github.com/om20an00/cloudpilot/sdk"
)

func newVolumeCmd(app *App, o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "volume",
		Aliases: []string{"volumes"},
		Short:   "Manage block storage volumes",
	}
	cmd.AddCommand(volumeList(app, o), volumeCreate(app, o), volumeDelete(app, o))
	return cmd
}

func volumeList(app *App, o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all volumes",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := app.session(o)
			if err != nil {
				return err
			}
			items, err := s.client.Volumes.ListAll(cmd.Context())
			if err != nil {
				return err
			}
			if items == nil {
				items = []linode.Volume{}
			}
			rows := make([][]string, 0, len(items))
			for _, v := range items {
				attached := "-"
				if v.LinodeID != nil {
					attached = strconv.Itoa(*v.LinodeID)
				}
				rows = append(rows, []string{strconv.Itoa(v.ID), v.Label, strconv.Itoa(v.Size), v.Region, output.Dash(v.Status), attached})
			}
			return render(cmd, s.format, items, []string{"ID", "LABEL", "SIZE (GB)", "REGION", "STATUS", "ATTACHED TO"}, rows)
		},
	}
}

func volumeCreate(app *App, o *options) *cobra.Command {
	var (
		req      linode.CreateVolumeRequest
		linodeID int
	)
	cmd := &cobra.Command{
		Use:     "create",
		Short:   "Create a volume",
		Example: "  cloudpilot volume create --label data --region us-east --size 20",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := app.session(o)
			if err != nil {
				return err
			}
			if linodeID > 0 {
				req.LinodeID = &linodeID
			}
			v, err := s.client.Volumes.Create(cmd.Context(), &req)
			if err != nil {
				return err
			}
			return renderKV(cmd, s.format, v, [][2]string{
				{"ID", strconv.Itoa(v.ID)}, {"Label", v.Label}, {"Size (GB)", strconv.Itoa(v.Size)},
				{"Region", v.Region}, {"Status", output.Dash(v.Status)},
			})
		},
	}
	f := cmd.Flags()
	f.StringVar(&req.Label, "label", "", "volume label (required)")
	f.StringVar(&req.Region, "region", "", "region ID (inferred from --linode-id if omitted)")
	f.IntVar(&req.Size, "size", 20, "size in GB (10-10240)")
	f.IntVar(&linodeID, "linode-id", 0, "instance ID to attach to")
	f.StringArrayVar(&req.Tags, "tag", nil, "tag to apply (repeatable)")
	_ = cmd.MarkFlagRequired("label")
	return cmd
}

func volumeDelete(app *App, o *options) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a volume (asks for confirmation)",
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
			v, err := s.client.Volumes.Get(cmd.Context(), id)
			if err != nil {
				return err
			}
			if !confirm(cmd, fmt.Sprintf("Permanently delete volume %d (%s)?", v.ID, v.Label), yes) {
				fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
				return nil
			}
			if err := s.client.Volumes.Delete(cmd.Context(), id); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted volume %d\n", id)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return cmd
}
