package cli

import (
	"bufio"
	"io"
	"os"

	"github.com/mp-lb/fitout/internal/apply"
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/mp-lb/fitout/internal/state"
	"github.com/spf13/cobra"
)

// runFlags are the flags install and uninstall share.
type runFlags struct {
	yes, dryRun, verbose bool
	only, skip           []string
	sudoPasswordFile     string
}

func (f *runFlags) add(cmd *cobra.Command) {
	cmd.Flags().BoolVarP(&f.yes, "yes", "y", false, "don't ask: use saved answers and defaults, never delete app data")
	cmd.Flags().BoolVar(&f.dryRun, "dry-run", false, "show the plan and change nothing")
	cmd.Flags().BoolVar(&f.verbose, "verbose", false, "print every line of every step")
	cmd.Flags().StringSliceVar(&f.only, "only", nil, "only these layers (ids or tags), plus what they need")
	cmd.Flags().StringVar(&f.sudoPasswordFile, "sudo-password-file", "", "read the admin password from this file (- for stdin), for runs with no terminal")
	cmd.Flags().StringSliceVar(&f.skip, "skip", nil, "skip these layers (ids or tags), and what needs them")
}

func (f *runFlags) options(manifestPath string, out io.Writer) apply.Options {
	return apply.Options{
		ManifestPath:     manifestPath,
		SelectionPath:    paths.Selection(),
		InputsPath:       paths.Inputs(),
		LogPath:          paths.Log(),
		Store:            state.Store{Root: paths.StateDir()},
		Yes:              f.yes,
		DryRun:           f.dryRun,
		Only:             f.only,
		Skip:             f.skip,
		SudoPasswordFile: f.sudoPasswordFile,
		Interactive:      isInteractive(),
		Verbose:          f.verbose,
		Width:            termWidth(),
		Out:              out,
		In:               bufio.NewReader(os.Stdin),
	}
}
