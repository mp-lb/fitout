package manifest

import "github.com/mp-lb/fitout/internal/platform"

// App is one installable app. A platform without a method is installed by hand
// from URL.
type App struct {
	Name  string  `yaml:"name"`
	URL   string  `yaml:"url"`
	MacOS *Method `yaml:"macos,omitempty"`
	Linux *Method `yaml:"linux,omitempty"`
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
