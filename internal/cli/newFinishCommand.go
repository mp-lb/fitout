package cli

import (
	"errors"
	"os"
	"strings"

	"github.com/mp-lb/fitout/internal/apply"
	"github.com/spf13/cobra"
)

func newFinishCommand() *cobra.Command {
	var logout bool
	cmd := &cobra.Command{
		Use:   "finish [--logout] <message>",
		Short: "Leave a message for the end of the run (for custom kinds)",
		Long: "Custom kinds call fitout finish for a step only the user can take once the run is over,\n" +
			"like restarting an app. Fitout shows each message once, at the end. With --logout the\n" +
			"message is one a logout takes care of, and Fitout offers to log out as the last step.",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := os.Getenv("FITOUT_FINISH")
			if path == "" {
				return errors.New("fitout finish only works inside a fitout run")
			}
			return apply.AddFinish(path, logout, strings.Join(args, " "))
		},
	}
	cmd.Flags().BoolVar(&logout, "logout", false, "a logout takes care of this")
	return cmd
}
