package cli

import (
	"errors"
	"os"
	"os/exec"

	"github.com/mp-lb/fitout/internal/journal"
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/spf13/cobra"
)

func newRunCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "run -- <command> [args...]",
		Short: "Run one change for a custom kind and log it",
		Long: "Custom kinds send every change through fitout run, which runs it and appends it to\n" +
			"the log under the current layer (from FITOUT_LAYER, FITOUT_RUN, FITOUT_ACTION).",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			logPath := os.Getenv("FITOUT_LOG")
			if logPath == "" {
				logPath = paths.Log()
			}
			r := &journal.Runner{
				LogPath: logPath,
				Run:     envOr("FITOUT_RUN", "manual"),
				Layer:   envOr("FITOUT_LAYER", "-"),
				Action:  envOr("FITOUT_ACTION", "-"),
				Out:     cmd.OutOrStdout(),
			}
			err := r.Exec(args[0], args[1:]...)
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				os.Exit(exit.ExitCode())
			}
			return err
		},
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
