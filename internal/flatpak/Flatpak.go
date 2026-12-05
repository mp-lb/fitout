package flatpak

import (
	"io"
	"os/exec"
)

const flathubRepo = "https://dl.flathub.org/repo/flathub.flatpakrepo"

// Flatpak installs desktop apps per user with the flatpak CLI, so installs
// never need admin rights and keep signature checking.
type Flatpak struct {
	Path string
	Out  io.Writer
}

// Locate finds the flatpak binary.
func Locate(out io.Writer) (*Flatpak, bool) {
	path, err := exec.LookPath("flatpak")
	if err != nil {
		return nil, false
	}
	return &Flatpak{Path: path, Out: out}, true
}

func (f *Flatpak) run(args ...string) error {
	cmd := exec.Command(f.Path, args...)
	cmd.Stdout, cmd.Stderr = f.Out, f.Out
	return cmd.Run()
}
