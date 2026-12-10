package manifest

import (
	"github.com/mp-lb/fitout/internal/hardware"
	"github.com/mp-lb/fitout/internal/platform"
)

// Layer is one thing on the machine, with an up and a down.
type Layer struct {
	ID string
	// Section is the top-level key the layer came from: layers or apps.
	Section   string
	Name      string
	URL       string
	Platforms []platform.OS
	Needs     []string
	Tags      []string
	Cleanup   []string
	Owns      Owns
	Default   bool
	// Finish is shown at the end of a run that brought the layer up, for
	// what only the user can do then ("restart Firefox").
	Finish string
	// Restart asks for a restart at the end of a run that brought the layer up.
	Restart bool
	// Hardware, when set, makes the layer a driver: offered only on a
	// computer with that device, and asked about with the other drivers.
	Hardware *hardware.Match
	// Spec applies on every OS unless Linux or MacOS overrides it.
	Spec  *Spec
	Linux *Spec
	MacOS *Spec
}

// Spec is a kind and its parameters.
type Spec struct {
	Kind   string
	Params map[string]string
}

// Label is the layer's display name.
func (l *Layer) Label() string {
	if l.Name != "" {
		return l.Name
	}
	return l.ID
}

// AppliesTo reports whether the layer is wanted on os at all.
func (l *Layer) AppliesTo(os platform.OS) bool {
	if len(l.Platforms) == 0 {
		return true
	}
	for _, p := range l.Platforms {
		if p == os {
			return true
		}
	}
	return false
}

// SpecFor returns how the layer is installed on os, or nil for by hand.
func (l *Layer) SpecFor(os platform.OS) *Spec {
	switch {
	case os == platform.Linux && l.Linux != nil:
		return l.Linux
	case os == platform.MacOS && l.MacOS != nil:
		return l.MacOS
	}
	return l.Spec
}

// AllTags is the layer's own tags plus the names of its kinds (so
// --only flatpak works), plus "apps" for layers from a 0.2 apps: section.
func (l *Layer) AllTags() []string {
	tags := append([]string{}, l.Tags...)
	add := func(t string) {
		for _, x := range tags {
			if x == t {
				return
			}
		}
		tags = append(tags, t)
	}
	for _, s := range []*Spec{l.Spec, l.Linux, l.MacOS} {
		if s != nil {
			add(s.Kind)
		}
	}
	if l.Section == "apps" {
		add("apps")
	}
	return tags
}

// HasTag reports whether the layer has tag (its kinds count).
func (l *Layer) HasTag(tag string) bool {
	for _, t := range l.AllTags() {
		if t == tag {
			return true
		}
	}
	return false
}
