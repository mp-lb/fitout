package kinds

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/mp-lb/fitout/internal/platform"
)

const brewInstall = `/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`

// Brew installs a Homebrew formula (Cask false) or cask (Cask true) on macOS.
// Fitout never installs Homebrew itself; it says how.
type Brew struct {
	base
	Cask bool
}

func (b Brew) Name() string {
	if b.Cask {
		return "cask"
	}
	return "brew"
}

func (Brew) Params() []Param          { return []Param{{Name: "id", Required: true}} }
func (Brew) Platforms() []platform.OS { return []platform.OS{platform.MacOS} }
func (Brew) Requires() []string       { return nil }
func (b Brew) flag() []string {
	if b.Cask {
		return []string{"--cask"}
	}
	return []string{"--formula"}
}

func (b Brew) Status(c *Context) (Status, error) {
	brew, ok := locateBrew()
	if !ok {
		return Status{}, nil
	}
	return Status{Present: succeeds(brew, append([]string{"list"}, append(b.flag(), c.Params["id"])...)...)}, nil
}

func (b Brew) Up(c *Context) error {
	brew, ok := locateBrew()
	if !ok {
		return fmt.Errorf("homebrew is not installed; install it with:\n  %s", brewInstall)
	}
	verb := "install"
	if c.Mode == Reinstall {
		verb = "reinstall"
	} else if c.Mode == Update {
		verb = "upgrade"
	}
	return c.Run.Exec(brew, append([]string{verb}, append(b.flag(), c.Params["id"])...)...)
}

func (b Brew) Down(c *Context) error {
	brew, ok := locateBrew()
	if !ok {
		return nil
	}
	return c.Run.Exec(brew, append([]string{"uninstall"}, append(b.flag(), c.Params["id"])...)...)
}

func locateBrew() (string, bool) {
	if path, err := exec.LookPath("brew"); err == nil {
		return path, true
	}
	candidates := []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew", "/home/linuxbrew/.linuxbrew/bin/brew"}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".linuxbrew", "bin", "brew"))
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, true
		}
	}
	return "", false
}
