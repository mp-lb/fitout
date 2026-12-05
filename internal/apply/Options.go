package apply

import "io"

// Options controls one apply run.
type Options struct {
	ManifestPath  string
	SelectionPath string
	// All installs every declared app without asking.
	All bool
	// Reselect asks about every app again, not just new ones.
	Reselect bool
	// Only limits the run to these app ids and skips CLI tools. Used by add.
	Only []string
	// Interactive allows prompts (picker, Homebrew installer).
	Interactive bool
	Out         io.Writer
}
