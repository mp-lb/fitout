package cli

import (
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/spf13/cobra"
)

// NewRootCommand builds the fitout command tree.
func NewRootCommand(version string) *cobra.Command {
	root := &cobra.Command{
		Use:          "fitout",
		Short:        "Set up a workstation from one file",
		Long:         "Fitout sets up a workstation from one file: apps, CLI tools and runtimes, on macOS and Linux.",
		Version:      version,
		SilenceUsage: true,
	}
	manifestPath := root.PersistentFlags().StringP("file", "f", paths.DefaultManifest(), "manifest file (env FITOUT_FILE)")
	root.AddCommand(newApplyCommand(manifestPath), newAddCommand(manifestPath))
	return root
}
