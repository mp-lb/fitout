package manifest

import "github.com/mp-lb/fitout/internal/platform"

// LayerKeys are the top-level keys that hold layers: layers, and apps from
// 0.2 manifests (whose layers also get the tag "apps").
var LayerKeys = []string{"layers", "apps"}

// Manifest declares everything a workstation should have.
type Manifest struct {
	// Kinds maps a custom kind's name to a pinned URL or a local path.
	Kinds map[string]string
	// Layers in file order.
	Layers []*Layer
	// Inputs are values asked once per machine and used in layers' parameters
	// as {id}, in file order.
	Inputs []Input
	// Restart ends every run that changed something by offering to restart.
	Restart bool
	// Junk lists disposable folders that uninstall deletes.
	Junk []string
	// LegacyTools is the 0.2 list form of tools: Homebrew formulae.
	LegacyTools []string
	// Dir is the manifest's folder, for resolving local kind paths.
	Dir string
}

// Layer returns the layer with id, or nil.
func (m *Manifest) Layer(id string) *Layer {
	for _, l := range m.Layers {
		if l.ID == id {
			return l
		}
	}
	return nil
}

// LayersFor returns the layers that apply to os, in file order.
func (m *Manifest) LayersFor(os platform.OS) []*Layer {
	var out []*Layer
	for _, l := range m.Layers {
		if l.AppliesTo(os) {
			out = append(out, l)
		}
	}
	return out
}
