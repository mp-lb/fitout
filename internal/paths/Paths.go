package paths

import (
	"os"
	"path/filepath"
)

// DefaultManifest is where the manifest lives unless --file or FITOUT_FILE
// says otherwise.
func DefaultManifest() string {
	if env := os.Getenv("FITOUT_FILE"); env != "" {
		return env
	}
	return filepath.Join(xdgDir("XDG_CONFIG_HOME", ".config"), "fitout", "fitout.yaml")
}

// StateDir holds this machine's choices, layer records and the log.
func StateDir() string {
	if env := os.Getenv("FITOUT_STATE_DIR"); env != "" {
		return env
	}
	return filepath.Join(xdgDir("XDG_STATE_HOME", filepath.Join(".local", "state")), "fitout")
}

// Selection is where this machine's choices are saved.
// Inputs is where this machine's answers to the manifest's inputs are kept.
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
