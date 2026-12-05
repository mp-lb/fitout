package manifest

import "github.com/mp-lb/fitout/internal/platform"

// App is one installable app. A platform without a method is installed by hand
// from URL. Platforms limits the app to some operating systems; empty means all.
type App struct {
	Name      string        `yaml:"name"`
	URL       string        `yaml:"url"`
	Platforms []platform.OS `yaml:"platforms,omitempty"`
	MacOS     *Method       `yaml:"macos,omitempty"`
	Linux     *Method       `yaml:"linux,omitempty"`
}

// AppliesTo reports whether the app is wanted on os at all.
func (a App) AppliesTo(os platform.OS) bool {
	if len(a.Platforms) == 0 {
		return true
	}
	for _, p := range a.Platforms {
		if p == os {
			return true
		}
	}
	return false
}

// MethodFor returns the automated install method for os, or nil for manual.
func (a App) MethodFor(os platform.OS) *Method {
	switch os {
	case platform.MacOS:
		return a.MacOS
	case platform.Linux:
		return a.Linux
	default:
		return nil
	}
}
