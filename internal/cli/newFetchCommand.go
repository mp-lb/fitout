package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/mp-lb/fitout/internal/fetch"
	"github.com/spf13/cobra"
)

func newFetchCommand() *cobra.Command {
	var sum string
	cmd := &cobra.Command{
		Use:   "fetch URL [--sha256 SUM]",
		Short: "Download a file once and print its local path (for custom kinds)",
		Long: "Custom kinds call fitout fetch instead of downloading themselves. It keeps the file in\n" +
			"FITOUT_CACHE and prints its path; a second fetch of the same file uses the copy. With\n" +
			"--sha256 the file is checked and keyed by its checksum; without, by its URL, so use\n" +
			"that only for URLs whose content never changes.\n\n" +
			"During a run, FITOUT_CACHE is a temporary folder deleted at the end, unless you set it:\n" +
			"then the files are kept there, and later runs (or other computers sharing the folder)\n" +
			"download nothing again.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cache := os.Getenv("FITOUT_CACHE")
			if cache == "" {
				return errors.New("fitout fetch needs FITOUT_CACHE (Fitout sets it during a run)")
			}
			p, err := fetch.Fetch(args[0], sum, cache)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), p)
			return nil
		},
	}
	cmd.Flags().StringVar(&sum, "sha256", "", "expected sha256, in hex")
	return cmd
}
