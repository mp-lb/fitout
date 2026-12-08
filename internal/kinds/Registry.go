package kinds

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/paths"
)

// Version is the running Fitout's version; registry kinds are fetched from
// its tag. Set by the CLI at start.
var Version = "dev"

// RegistryURL is where kinds that aren't built in and aren't listed under a
// manifest's kinds: come from: the kinds folder of Fitout's own repo, at the
// tag of this release (main for dev builds). FITOUT_KINDS overrides it with
// another URL or a local folder.
func RegistryURL() string {
	if v := os.Getenv("FITOUT_KINDS"); v != "" {
		return v
	}
	ref := mainCommit()
	if Version != "dev" && Version != "" {
		ref = Version
		if !strings.HasPrefix(ref, "v") {
			ref = "v" + ref
		}
	}
	return "https://raw.githubusercontent.com/mp-lb/fitout/" + ref + "/kinds/"
}

var mainRef struct {
	once sync.Once
	ref  string
}

// mainCommit is main's current commit, looked up once per run, so a dev
// build pins kinds to an exact commit (cached copies and records stay
// exact). Falls back to "main" if GitHub can't be reached.
func mainCommit() string {
	mainRef.once.Do(func() {
		mainRef.ref = "main"
		req, err := http.NewRequest("GET", "https://api.github.com/repos/mp-lb/fitout/commits/main", nil)
		if err != nil {
			return
		}
		req.Header.Set("Accept", "application/vnd.github.sha")
		resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(io.LimitReader(resp.Body, 100))
		sha := strings.TrimSpace(string(body))
		if err == nil && resp.StatusCode == http.StatusOK && len(sha) == 40 {
			mainRef.ref = sha
		}
	})
	return mainRef.ref
}

// Registry finds the kind for a layer: built-in, custom from the manifest's
// kinds:, a one-off script folder, or Fitout's kind registry.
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
		source = registrySource(spec.Kind)
	}
	dir := r.resolve(source)
	if strings.HasPrefix(source, "https://") {
		var err error
		if dir, err = Fetch(source, r.cache); err != nil {
			if !ok {
				return nil, nil, fmt.Errorf("unknown kind %q: not built in, not under kinds:, and not in the registry (%w)", spec.Kind, err)
			}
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

// registrySource is the registry folder for a kind name.
func registrySource(name string) string {
	base := RegistryURL()
	if strings.HasPrefix(base, "https://") {
		return strings.TrimSuffix(base, "/") + "/" + name + "/"
	}
	return filepath.Join(paths.Expand(base), name)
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
