package brew

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Locate finds the brew binary on PATH or in Homebrew's standard prefixes.
func Locate() (string, bool) {
	if path, err := exec.LookPath("brew"); err == nil {
		return path, true
	}
	candidates := []string{
		"/opt/homebrew/bin/brew",
		"/usr/local/bin/brew",
		"/home/linuxbrew/.linuxbrew/bin/brew",
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".linuxbrew", "bin", "brew"))
	}
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, true
		}
	}
	return "", false
}
