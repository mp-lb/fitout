package brew

import (
	"fmt"
	"os"
	"os/exec"
)

// Bundle runs `brew bundle` on the given Brewfile content.
func Bundle(brewPath, brewfile string) error {
	file, err := os.CreateTemp("", "fitout-*.Brewfile")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := file.WriteString(brewfile); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	cmd := exec.Command(brewPath, "bundle", "--file", file.Name())
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("brew bundle failed: %w", err)
	}
	return nil
}
