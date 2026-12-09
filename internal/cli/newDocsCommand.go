package cli

import (
	"fmt"
	"strings"

	"github.com/mp-lb/fitout/internal/docs"
	"github.com/spf13/cobra"
)

func newDocsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "docs [topic]",
		Short: "Read Fitout's docs: what it does and how to use it",
		Long:  "Prints Fitout's built-in docs. Topics: " + strings.Join(docs.Topics, ", ") + ".",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			topic := ""
			if len(args) == 1 {
				topic = args[0]
			}
			text, err := docs.Page(topic)
			if err != nil {
				return err
			}
			fmt.Fprint(cmd.OutOrStdout(), text)
			return nil
		},
	}
}
