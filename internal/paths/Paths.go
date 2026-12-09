package paths

import (
	"os"
	"path/filepath"
	"strings"
)

// DefaultManifest is where the manifest lives unless --file or FITOUT_FILE
// says otherwise.
// DefaultManifest is FITOUT_FILE, else the manifest this computer last
// installed from, else ~/.config/fitout/fitout.yaml.
func DefaultManifest() string {
	if env := os.Getenv("FITOUT_FILE"); env != "" {
		return env
	}
	if data, err := os.ReadFile(RememberedManifest()); err == nil {
		if p := strings.TrimSpace(string(data)); p != "" {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return filepath.Join(xdgDir("XDG_CONFIG_HOME", ".config"), "fitout", "fitout.yaml")
}

// RememberedManifest holds the path of the manifest this computer last
// installed from, so later commands need no --file.
func RememberedManifest() string {
	return filepath.Join(StateDir(), "manifest-path")
}

// RememberManifest saves path as this computer's manifest.
func RememberManifest(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(StateDir(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(RememberedManifest(), []byte(abs+"\n"), 0o644)
}

// StateDir holds this computer's choices, layer records and the log.
func StateDir() string {
	if env := os.Getenv("FITOUT_STATE_DIR"); env != "" {
		return env
	}
	return filepath.Join(xdgDir("XDG_STATE_HOME", filepath.Join(".local", "state")), "fitout")
}

// Selection is where this computer's choices are saved.
// Inputs is where this computer's answers to the manifest's inputs are kept.
func Inputs() string {
	return filepath.Join(StateDir(), "inputs.yaml")
}

func Selection() string {
	return filepath.Join(StateDir(), "selection.yaml")
}

// Log is the append-only history of changes.
func Log() string {
	return filepath.Join(StateDir(), "log.jsonl")
}

// Home returns the user's home folder.
func Home() string {
	home, _ := os.UserHomeDir()
	return home
}

// Expand replaces a leading ~ with the home folder.
func Expand(path string) string {
	if path == "~" {
		return Home()
	}
	if len(path) > 1 && path[:2] == "~/" {
		return filepath.Join(Home(), path[2:])
	}
	return path
}

func xdgDir(env, fallback string) string {
	if dir := os.Getenv(env); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fallback
	}
	return filepath.Join(home, fallback)
}
