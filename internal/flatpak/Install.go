package flatpak

import (
	"fmt"

	"github.com/mp-lb/fitout/internal/manifest"
)

// Install installs one app for the current user, from its .flatpakref when it
// has one and from Flathub otherwise. Installed apps are skipped.
func (f *Flatpak) Install(m manifest.Method) error {
	if f.IsInstalled(m.Flatpak) {
		fmt.Fprintf(f.Out, "Using %s\n", m.Flatpak)
		return nil
	}
	fmt.Fprintf(f.Out, "Installing %s\n", m.Flatpak)
	if m.Ref != "" {
		return f.run("install", "--user", "-y", "--noninteractive", m.Ref)
	}
	if err := f.run("remote-add", "--user", "--if-not-exists", "flathub", flathubRepo); err != nil {
		return fmt.Errorf("add flathub remote: %w", err)
	}
	return f.run("install", "--user", "-y", "--noninteractive", "flathub", m.Flatpak)
}
