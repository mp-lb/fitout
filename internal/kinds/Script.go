package kinds

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/mp-lb/fitout/internal/platform"
	"go.yaml.in/yaml/v3"
)

// ScriptFiles are the files a custom kind folder may hold.
var ScriptFiles = []string{"kind.yaml", "up.sh", "down.sh", "status.sh"}

// Def is a custom kind's kind.yaml.
type Def struct {
	Params map[string]struct {
		Required bool   `yaml:"required"`
		Default  string `yaml:"default"`
	} `yaml:"params"`
	Requires []string `yaml:"requires"`
	// Needs are kinds this one builds on; see Kind.Needs.
	Needs []string `yaml:"needs"`
	// Owns lists paths the tool keeps things in (see Owns); OneWay says up is
	// not undone (removing preinstalled apps).
	Owns   Owns `yaml:"owns"`
	OneWay bool `yaml:"one-way"`
	// Files are extra files the scripts use (for example lib.sh), in the
	// same folder: copied at up and fetched with the kind.
	Files     []string      `yaml:"files"`
	Root      bool          `yaml:"root"`
	Platforms []platform.OS `yaml:"platforms"`
}

// Script is a custom kind: a folder with up.sh and down.sh (and optionally
// kind.yaml and status.sh). Up copies the folder into the layer's state, and
// down always runs that copy.
type Script struct {
	KindName string
	Dir      string
	Def      Def
	// HasDef is false for a one-off script folder without kind.yaml: then any
	// parameters are accepted.
	HasDef bool
}

// LoadScript reads a custom kind folder.
func LoadScript(name, dir string) (*Script, error) {
	for _, f := range []string{"up.sh", "down.sh"} {
		if !exists(filepath.Join(dir, f)) {
			return nil, fmt.Errorf("kind %s: %s has no %s", name, dir, f)
		}
	}
	s := &Script{KindName: name, Dir: dir}
	data, err := os.ReadFile(filepath.Join(dir, "kind.yaml"))
	if err == nil {
		dec := yaml.NewDecoder(bytes.NewReader(data))
		dec.KnownFields(true)
		if err := dec.Decode(&s.Def); err != nil && err.Error() != "EOF" {
			return nil, fmt.Errorf("kind %s: kind.yaml: %w", name, err)
		}
		s.HasDef = true
		for _, f := range s.Def.Files {
			if err := checkFileName(f); err != nil {
				return nil, fmt.Errorf("kind %s: files: %w", name, err)
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return s, nil
}

func (s *Script) Name() string { return s.KindName }

func (s *Script) Params() []Param {
	if !s.HasDef {
		return nil
	}
	out := []Param{}
	for name, p := range s.Def.Params {
		out = append(out, Param{Name: name, Required: p.Required, Default: p.Default})
	}
	return out
}

func (s *Script) Validate(map[string]string) error { return nil }
func (s *Script) Platforms() []platform.OS         { return s.Def.Platforms }
func (s *Script) Root() bool                       { return s.Def.Root }
func (s *Script) Requires() []string               { return s.Def.Requires }
func (s *Script) Needs() []string                  { return s.Def.Needs }
func (s *Script) Owns() Owns                       { return s.Def.Owns }
func (s *Script) OneWay() bool                     { return s.Def.OneWay }

// Status runs status.sh if the kind has one: it prints "up <version>" or
// "down", and optionally "available <version>".
func (s *Script) Status(c *Context) (Status, error) {
	script := filepath.Join(s.Dir, "status.sh")
	if !exists(script) {
		return Status{}, nil
	}
	cmd := exec.Command("bash", script)
	cmd.Dir = s.Dir
	cmd.Env = s.env(c, "status")
	out, err := cmd.Output()
	if err != nil {
		return Status{}, fmt.Errorf("%s status.sh: %w", s.KindName, err)
	}
	var st Status
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case "up":
			st.Present = true
			if len(f) > 1 {
				st.Version = f[1]
			}
		case "available":
			if len(f) > 1 {
				st.Available = f[1]
			}
		}
	}
	return st, nil
}

// Up copies the kind into the layer's state, then runs the copy's up.sh.
func (s *Script) Up(c *Context) error {
	copyDir := filepath.Join(c.Meta, "kind")
	if err := os.MkdirAll(copyDir, 0o755); err != nil {
		return err
	}
	for _, f := range append(append([]string{}, ScriptFiles...), s.Def.Files...) {
		data, err := os.ReadFile(filepath.Join(s.Dir, f))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(copyDir, f), data, 0o755); err != nil {
			return err
		}
	}
	return s.run(c, copyDir, "up")
}

// Down runs down.sh from the copy made at up.
func (s *Script) Down(c *Context) error {
	return s.run(c, s.Dir, "down")
}

func (s *Script) run(c *Context, dir, action string) error {
	script := filepath.Join(dir, action+".sh")
	cmd := exec.Command("bash", script)
	cmd.Dir = dir
	cmd.Env = s.env(c, action)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, c.Out, c.Out
	err := cmd.Run()
	c.Run.Log(action+".sh ("+s.KindName+")", err)
	return err
}

func (s *Script) env(c *Context, action string) []string {
	env := os.Environ()
	if exe, err := os.Executable(); err == nil {
		env = append(env, "PATH="+filepath.Dir(exe)+string(os.PathListSeparator)+os.Getenv("PATH"))
		env = append(env, "FITOUT_BIN="+exe)
	}
	env = append(env,
		"FITOUT_LAYER="+c.Layer,
		"FITOUT_STATE="+c.State,
		"FITOUT_MODE="+string(c.Mode),
		"FITOUT_ACTION="+action,
		"FITOUT_MANIFEST_DIR="+c.ManifestDir,
		"FITOUT_FINISH="+c.Finish,
	)
	if c.Run != nil {
		env = append(env, "FITOUT_RUN="+c.Run.Run, "FITOUT_LOG="+c.Run.LogPath)
	}
	for k, v := range c.Params {
		env = append(env, "FITOUT_PARAM_"+envName(k)+"="+v)
	}
	return env
}

func envName(param string) string {
	return strings.ToUpper(strings.NewReplacer("-", "_", ".", "_").Replace(param))
}

// checkFileName allows plain file names only, so a kind can't reach outside
// its folder.
func checkFileName(f string) error {
	if f == "" || f != filepath.Base(f) || f == "." || f == ".." {
		return fmt.Errorf("%q must be a plain file name in the kind's folder", f)
	}
	return nil
}
