package cli

import (
	"fmt"
	"os"

	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/spf13/cobra"
)

func newRemoveCommand(manifestPath *string) *cobra.Command {
	var f runFlags
	var keepUp bool
	cmd := &cobra.Command{
		Use:   "remove <id>",
		Short: "Take a layer down and remove it from the manifest",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			if !keepUp {
				opts := f.options(*manifestPath, cmd.OutOrStdout())
				opts.Only = []string{id}
				if err := runUninstall(opts); err != nil {
					return err
				}
				if opts.DryRun {
					return nil
				}
				if _, up, _ := opts.Store.Load(id); up {
					return fmt.Errorf("%s is still up, so it stays in the manifest", id)
				}
			}
			data, err := os.ReadFile(*manifestPath)
			if err != nil {
				return err
			}
			updated, err := manifest.RemoveLayer(data, id)
			if err != nil {
				return err
			}
			if err := os.WriteFile(*manifestPath, updated, 0o644); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Removed %s from %s\n", id, *manifestPath)
			return nil
		},
	}
	f.add(cmd)
	cmd.Flags().BoolVar(&keepUp, "keep", false, "only edit the manifest; leave the layer up")
	return cmd
}
