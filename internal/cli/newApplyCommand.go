package cli

import (
	"github.com/mp-lb/fitout/internal/apply"
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/spf13/cobra"
)

func newApplyCommand(manifestPath *string) *cobra.Command {
	var all, reselect bool
	cmd := &cobra.Command{
		Use:   "apply",
		Short: "Install the manifest's tools, chosen apps and runtimes",
		Long: "Apply makes this machine match the manifest. The first time it sees an app it asks\n" +
			"whether you want it, and remembers the answer. CLI tools are always installed.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return apply.Run(apply.Options{
				ManifestPath:  *manifestPath,
				SelectionPath: paths.Selection(),
				All:           all,
				Reselect:      reselect,
				Interactive:   isInteractive(),
				Out:           cmd.OutOrStdout(),
			})
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "install every app without asking")
	cmd.Flags().BoolVar(&reselect, "reselect", false, "ask about every app again")
	return cmd
}
