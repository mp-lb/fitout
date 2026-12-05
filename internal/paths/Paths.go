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

// Selection is where this machine's app choices are saved.
func Selection() string {
	return filepath.Join(xdgDir("XDG_STATE_HOME", filepath.Join(".local", "state")), "fitout", "selection.yaml")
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
