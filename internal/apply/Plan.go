package apply

import (
	"github.com/mp-lb/fitout/internal/kinds"
	"github.com/mp-lb/fitout/internal/manifest"
)

// Action is what a run does to one layer.
type Action string

const (
	ActUp        Action = "up"
	ActUpdate    Action = "update"
	ActReinstall Action = "reinstall"
	// ActReplace takes a layer down as recorded, then up as the manifest
	// now says: its parameters or kind changed since it came up.
	ActReplace Action = "replace"
	ActDown    Action = "down"
	ActSkip    Action = "skip"
)

// Step is one layer in a plan.
type Step struct {
	ID      string
	Label   string
	Section string
	Tags    []string
	Action  Action
	Note    string
	Kind    kinds.Kind
	Custom  bool
	Params  map[string]string
	Needs   []string
	Cleanup []string
	// Owns is the layer's own owned paths (the kind adds its).
	Owns kinds.Owns
	// Safe lists the owned safe paths down will delete (new since up),
	// worked out when planning an uninstall, for showing.
	Safe []string
	// Finish is the manifest's message for the end of the run.
	Finish string
	// Restart: the layer asks for a restart once it's up.
	Restart bool
	// AppData is runtime data down deletes too (only when the user said so).
	AppData []string
	// Old is the layer as recorded, taken down first when replacing.
	Old *Step
}

// Plan is everything one run will do, in order.
type Plan struct {
	Verb   string
	Steps  []*Step
	Manual []*manifest.Layer
	Junk   []string
	Notes  []string
	// Restart offers to restart the computer once the run succeeds.
	Restart bool
}

// Active returns the steps that change something.
func (p *Plan) Active() []*Step {
	var out []*Step
	for _, s := range p.Steps {
		if s.Action != ActSkip {
			out = append(out, s)
		}
	}
	return out
}

// Root reports whether any step that runs needs the admin password.
func (p *Plan) Root() bool {
	for _, s := range p.Active() {
		if kinds.NeedsRoot(s.Kind, s.Params) {
			return true
		}
	}
	return false
}
