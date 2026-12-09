package state

import (
	"time"

	"github.com/mp-lb/fitout/internal/manifest"
)

// Record is what Fitout keeps about a layer while it is up. Down reads it,
// not the manifest, so a layer removed from the manifest can still go down.
type Record struct {
	ID      string            `yaml:"id"`
	Name    string            `yaml:"name,omitempty"`
	Section string            `yaml:"section,omitempty"`
	Tags    []string          `yaml:"tags,omitempty"`
	Kind    string            `yaml:"kind"`
	Custom  bool              `yaml:"custom,omitempty"`
	Params  map[string]string `yaml:"params,omitempty"`
	Needs   []string          `yaml:"needs,omitempty"`
	Cleanup []string          `yaml:"cleanup,omitempty"`
	Owns    manifest.Owns     `yaml:"owns,omitempty"`
	// Status is "partial" from the first change until up finishes, then "up".
	Status string    `yaml:"status"`
	Since  time.Time `yaml:"since"`
}

const (
	Partial = "partial"
	Up      = "up"
)
