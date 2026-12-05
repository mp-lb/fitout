package brew

import (
	"fmt"
	"os"
	"os/exec"
)

const installScript = `/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`

// Install runs Homebrew's official installer attached to the terminal, so it
// can ask for the user's password itself.
func Install() (string, error) {
	cmd := exec.Command("/bin/bash", "-c", installScript)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("homebrew installer failed: %w", err)
	}
	path, ok := Locate()
	if !ok {
		return "", fmt.Errorf("homebrew installed but brew was not found")
	}
	return path, nil
}

// InstallCommand is the manual command shown when Fitout cannot run the
// installer itself.
func InstallCommand() string {
	return installScript
}
