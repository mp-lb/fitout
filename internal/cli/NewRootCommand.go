package cli

import (
	"github.com/mp-lb/fitout/internal/kinds"
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/spf13/cobra"
)

// NewRootCommand builds the fitout command tree.
func NewRootCommand(version string) *cobra.Command {
	kinds.Version = version
	root := &cobra.Command{
		Use:   "fitout",
		Short: "Set up a workstation from one file, and undo it",
		Long: "Fitout sets up a workstation from one manifest of layers (apps, tools, runtimes,\n" +
			"settings, custom steps), each with an up and a down. It plans first, asks once,\n" +
			"then runs; every change is recorded so it can be undone.\n\n" +
			"State and the log live in " + paths.StateDir() + ".",
		Version:      version,
		SilenceUsage: true,
	}
	manifestPath := root.PersistentFlags().StringP("file", "f", paths.DefaultManifest(), "manifest file (env FITOUT_FILE; default: the one last installed from)")
	root.AddCommand(
		newInstallCommand(manifestPath),
		newUninstallCommand(manifestPath),
		newStatusCommand(manifestPath),
		newLogCommand(),
		newDocsCommand(),
		newRunCommand(), newFinishCommand(), newFetchCommand(),
		newAddCommand(manifestPath),
		newRemoveCommand(manifestPath),
	)
	return root
}
