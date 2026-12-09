package cli

import (
	"errors"
	"os"

	"github.com/mp-lb/fitout/internal/apply"
	"github.com/mp-lb/fitout/internal/journal"
	"github.com/mp-lb/fitout/internal/kinds"
	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/spf13/cobra"
)

func newUninstallCommand(manifestPath *string) *cobra.Command {
	var f runFlags
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Take layers down, back to how the computer was",
		Long: "Uninstall takes down every layer that is up (or those named with --only),\n" +
			"reversing exactly what each recorded, then deletes the manifest's junk folders.\n" +
			"It works from the records, so layers removed from the manifest still go down.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runUninstall(f.options(*manifestPath, cmd.OutOrStdout()))
		},
	}
	f.add(cmd)
	return cmd
}

func runUninstall(opts apply.Options) error {
	m, err := manifest.Load(opts.ManifestPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		m = nil
	}
	reg := kinds.NewRegistry(m, opts.Store.CacheDir())
	plan, err := apply.PlanUninstall(m, reg, opts)
	if err != nil {
		return err
	}
	runID := journal.NewRunID()
	ok, err := apply.Confirm(plan, opts, runID)
	if err != nil || !ok {
		return err
	}
	return apply.Execute(plan, opts, runID)
}
