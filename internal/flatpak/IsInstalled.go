package flatpak

import "os/exec"

// IsInstalled reports whether the app is installed for this user or
// system-wide, so Fitout never installs a second copy.
func (f *Flatpak) IsInstalled(appID string) bool {
	return exec.Command(f.Path, "info", appID).Run() == nil
}
