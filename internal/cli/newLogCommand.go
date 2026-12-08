package cli

import (
	"fmt"
	"time"

	"github.com/mp-lb/fitout/internal/journal"
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/spf13/cobra"
)

func newLogCommand() *cobra.Command {
	var layer, since string
	cmd := &cobra.Command{
		Use:   "log",
		Short: "Show the history of changes",
		Long:  "Every change Fitout and its kinds make is appended to " + paths.Log() + ".",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var from time.Time
			if since != "" {
				var err error
				if from, err = time.ParseInLocation("2006-01-02", since, time.Local); err != nil {
					return fmt.Errorf("--since takes a date like 2026-12-09")
				}
			}
			entries, err := journal.Read(paths.Log())
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			for _, e := range entries {
				if (layer != "" && e.Layer != layer) || e.Time.Before(from) {
					continue
				}
				fmt.Fprintf(out, "%s  %s  %-14s %-9s %-8s %s\n", e.Time.Local().Format("2006-01-02 15:04:05"), e.Run, e.Layer, e.Action, short(e.Result), e.Step)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&layer, "layer", "", "only this layer")
	cmd.Flags().StringVar(&since, "since", "", "only from this date (YYYY-MM-DD)")
	return cmd
}

func short(result string) string {
	if len(result) > 6 && result[:6] == "failed" {
		return "failed"
	}
	return result
}
