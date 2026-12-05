package mise

import (
	"fmt"
	"os"
	"os/exec"
)

// InstallGlobal installs the runtimes in mise's global config. It runs from
// the home directory so project config files are not picked up. It reports
// false when mise is not installed.
func InstallGlobal() (bool, error) {
	path, err := exec.LookPath("mise")
	if err != nil {
		return false, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return true, err
	}
	cmd := exec.Command(path, "install")
	cmd.Dir = home
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return true, fmt.Errorf("mise install failed: %w", err)
	}
	return true, nil
}
