// Package apply plans and runs installs and uninstalls: plan everything,
// show it, confirm once, then execute with no further questions.
package apply

import (
	"bufio"
	"io"

	"github.com/mp-lb/fitout/internal/state"
)

// Options controls one run.
type Options struct {
	ManifestPath  string
	SelectionPath string
	// InputsPath holds this computer's answers to the manifest's inputs.
	InputsPath string
	LogPath    string
	Store      state.Store
	// All chooses every layer without asking.
	All bool
	// Reselect asks about every layer again, not just new ones.
	Reselect bool
	// Yes never asks: saved answers and defaults, no app data deleted.
	Yes bool
	// DryRun shows the plan and stops.
	DryRun bool
	// Only and Skip narrow the run, by layer id or tag.
	Only, Skip []string
	// Reinstall lists layers to reinstall even if they are up.
	Reinstall []string
	// SudoPasswordFile holds the admin password ("-" for stdin), for runs
	// with no terminal. Only its path is kept here, never the password.
	SudoPasswordFile string
	// Interactive allows questions (a terminal is attached).
	Interactive bool
	// Verbose prints every line of every step instead of the live view.
	Verbose bool
	// Width is the terminal's width, 0 when not a terminal.
	Width int
	Out   io.Writer
	In    *bufio.Reader
}
