// Package kinds holds the adapters. Each kind says how one type of layer
// goes up and down; the rest of Fitout never knows what a Flatpak or an rpm
// is.
package kinds

import (
	"io"

	"github.com/mp-lb/fitout/internal/journal"
	"github.com/mp-lb/fitout/internal/platform"
)

// Kind is the adapter every layer type implements.
type Kind interface {
	Name() string
	// Params lists the parameters a layer may set. Nil means any.
	Params() []Param
	// Validate checks parameters beyond required and unknown ones.
	Validate(params map[string]string) error
	// Platforms the kind works on; empty means all.
	Platforms() []platform.OS
	// Root reports whether up or down needs the admin password.
	Root() bool
	// Requires lists commands that must exist just before the layer runs.
	Requires() []string
	// Needs lists kinds this kind builds on: every layer of this kind needs
	// the manifest's layers of those kinds (mise-tool needs mise).
	Needs() []string
	// Status reports whether the thing is on the machine, whoever put it there.
	Status(c *Context) (Status, error)
	Up(c *Context) error
	Down(c *Context) error
}

// RootForParams is implemented by kinds where needing root depends on the
// layer, not the kind (an inline layer with root: yes).
type RootForParams interface {
	RootFor(params map[string]string) bool
}

// NeedsRoot reports whether a layer of kind k with params needs root.
func NeedsRoot(k Kind, params map[string]string) bool {
	if r, ok := k.(RootForParams); ok {
		return r.RootFor(params)
	}
	return k.Root()
}

// Param is one parameter a kind accepts.
type Param struct {
	Name     string
	Required bool
	Default  string
}

// Status is what a kind sees on the machine.
type Status struct {
	Present   bool
	Version   string
	Available string
}

// Mode says why up runs.
type Mode string

const (
	Install   Mode = "install"
	Update    Mode = "update"
	Reinstall Mode = "reinstall"
)

// Context is everything a kind gets for one layer.
type Context struct {
	Layer  string
	Name   string
	Params map[string]string
	// State is the layer's folder for the kind's own records.
	State string
	// Meta is Fitout's folder inside State (kind copy, record).
	Meta string
	// Shared is a folder shared by every layer of this kind.
	Shared string
	// ManifestDir is the manifest's folder, for files a layer refers to.
	ManifestDir string
	// Finish is the file `fitout finish` appends to, read at the end of the run.
	Finish      string
	Mode        Mode
	Run         *journal.Runner
	Out         io.Writer
	Interactive bool
}
