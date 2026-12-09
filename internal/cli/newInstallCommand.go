package cli

import (
	"github.com/mp-lb/fitout/internal/apply"
	"github.com/mp-lb/fitout/internal/journal"
	"github.com/mp-lb/fitout/internal/kinds"
	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/mp-lb/fitout/internal/platform"
	"github.com/spf13/cobra"
)

func newInstallCommand(manifestPath *string) *cobra.Command {
	var f runFlags
	var all, reselect bool
	var reinstall []string
	cmd := &cobra.Command{
		Use:     "install",
		Aliases: []string{"apply"},
		Short:   "Bring up the layers you choose",
		Long: "Install makes this computer match the manifest. The first time it sees a layer it\n" +
			"asks whether you want it and remembers the answer. It shows the whole plan and asks\n" +
			"once before changing anything.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts := f.options(*manifestPath, cmd.OutOrStdout())
			opts.All, opts.Reselect, opts.Reinstall = all, reselect, reinstall
			return runInstall(opts)
		},
	}
	f.add(cmd)
	cmd.Flags().BoolVar(&all, "all", false, "choose every layer without asking")
	cmd.Flags().BoolVar(&reselect, "reselect", false, "ask about every layer again")
	cmd.Flags().StringSliceVar(&reinstall, "reinstall", nil, "reinstall these layers even if they are up")
	return cmd
}

func runInstall(opts apply.Options) error {
	m, err := manifest.Load(opts.ManifestPath)
	if err != nil {
		return err
	}
	if !opts.DryRun {
		if err := paths.RememberManifest(opts.ManifestPath); err != nil {
			return err
		}
	}
	os, err := platform.Current()
	if err != nil {
		return err
	}
	reg := kinds.NewRegistry(m, opts.Store.CacheDir())
	plan, err := apply.PlanInstall(m, os, reg, opts)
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
