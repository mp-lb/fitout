// Package progress renders a run's step events: a step starts, writes
// output, and ends. The run's logic sends events; a Reporter decides how
// they look. Plain prints everything (pipes, CI, --verbose); Live keeps the
// running step pinned with a few lines of its output and collapses each
// finished step to one line.
package progress

import (
	"io"
	"time"
)

// Step is what a reporter knows about the step that's starting.
type Step struct {
	ID     string
	Action string
	N      int
	Total  int
	// Interactive steps need the keyboard (a manual step), so they're
	// printed plainly even in the live view.
	Interactive bool
	// LogPath, if set, is where the step's full output is saved.
	LogPath string
}

// Reporter receives a run's step events.
type Reporter interface {
	// Start begins a step and returns the writer for its output.
	Start(s Step) io.Writer
	// Done ends the current step.
	Done(err error, took time.Duration)
	// Note prints a line between steps ("x: not run, ...").
	Note(msg string)
}
