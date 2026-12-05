package cli

import "github.com/spf13/cobra"

// NewRootCommand builds the fitout command tree.
func NewRootCommand(version string) *cobra.Command {
	return &cobra.Command{
		Use:           "fitout",
		Short:         "Set up a workstation from one file",
		Long:          "Fitout sets up a workstation from one file: apps, CLI tools and runtimes, on macOS and Linux.",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: false,
	}
}
