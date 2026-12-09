package cli

import (
	"errors"
	"os"
	"strings"

	"github.com/mp-lb/fitout/internal/apply"
	"github.com/spf13/cobra"
)

func newFinishCommand() *cobra.Command {
	var restart, logout bool
	cmd := &cobra.Command{
		Use:   "finish [--restart] [message]",
		Short: "Leave a message for the end of the run (for custom kinds)",
		Long: "Custom kinds call fitout finish for a step only the user can take once the run is over,\n" +
			"like restarting an app. Fitout shows each message once, at the end. With --restart the\n" +
			"step needs a restart (a PATH change, a new login shell), and Fitout offers to restart\n" +
			"as the last step of a successful run. Call it only when the step changed something.",
		RunE: func(cmd *cobra.Command, args []string) error {
			path := os.Getenv("FITOUT_FINISH")
			if path == "" {
				return errors.New("fitout finish only works inside a fitout run")
			}
			if len(args) == 0 && !restart && !logout {
				return errors.New("give a message, --restart, or both")
			}
			return apply.AddFinish(path, restart || logout, strings.Join(args, " "))
		},
	}
	cmd.Flags().BoolVar(&restart, "restart", false, "the step needs a restart")
	cmd.Flags().BoolVar(&logout, "logout", false, "same as --restart (kept for older kinds)")
	_ = cmd.Flags().MarkHidden("logout")
	return cmd
}
