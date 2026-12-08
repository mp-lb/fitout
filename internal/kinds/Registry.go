package kinds

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/paths"
)

// Registry finds the kind for a layer: built-in, custom from the manifest's
// kinds:, or a one-off script folder.
type Registry struct {
	builtin map[string]Kind
	sources map[string]string
	loaded  map[string]Kind
	dir     string
	cache   string
}

// NewRegistry knows the built-in kinds and the manifest's custom kinds.
// Custom kinds load on first use.
func NewRegistry(m *manifest.Manifest, cache string) *Registry {
	r := &Registry{builtin: map[string]Kind{}, sources: map[string]string{}, loaded: map[string]Kind{}, cache: cache}
	for _, k := range []Kind{Flatpak{}, User{}, Sh{}, Brew{}, Brew{Cask: true}} {
		r.builtin[k.Name()] = k
	}
	if m != nil {
		r.sources = m.Kinds
		r.dir = m.Dir
	}
	return r
}

// Builtin reports whether name is a kind Fitout ships.
func (r *Registry) Builtin(name string) bool {
	_, ok := r.builtin[name]
	return ok || name == "script"
}

// ForSpec returns the kind for a layer's spec, with the parameters to pass
// it (a script layer's path is used here, not passed on).
func (r *Registry) ForSpec(spec *manifest.Spec) (Kind, map[string]string, error) {
	params := map[string]string{}
	for k, v := range spec.Params {
		params[k] = v
	}
	if spec.Kind == "script" {
		path, ok := params["path"]
		if !ok {
			return nil, nil, fmt.Errorf("script needs path (a folder with up.sh and down.sh)")
		}
		delete(params, "path")
		s, err := LoadScript("script", r.resolve(path))
		return s, params, err
	}
	if k, ok := r.builtin[spec.Kind]; ok {
		return k, params, nil
	}
	if k, ok := r.loaded[spec.Kind]; ok {
		return k, params, nil
	}
	source, ok := r.sources[spec.Kind]
	if !ok {
		return nil, nil, fmt.Errorf("unknown kind %q (add it under kinds:)", spec.Kind)
	}
	dir := r.resolve(source)
	if strings.HasPrefix(source, "https://") {
		var err error
		if dir, err = Fetch(source, r.cache); err != nil {
			return nil, nil, err
		}
	}
	s, err := LoadScript(spec.Kind, dir)
	if err != nil {
		return nil, nil, err
	}
	r.loaded[spec.Kind] = s
	return s, params, nil
}

// ForRecord returns the kind that takes a recorded layer down: the copy kept
// in its state for custom kinds, the built-in otherwise.
func (r *Registry) ForRecord(kind string, custom bool, meta string) (Kind, error) {
	if custom {
		return LoadScript(kind, filepath.Join(meta, "kind"))
	}
	if k, ok := r.builtin[kind]; ok {
		return k, nil
	}
	return nil, fmt.Errorf("unknown kind %q", kind)
}

func (r *Registry) resolve(path string) string {
	if strings.HasPrefix(path, "https://") || filepath.IsAbs(path) {
		return path
	}
	if strings.HasPrefix(path, "~/") {
		return paths.Expand(path)
	}
	return filepath.Join(r.dir, path)
}
