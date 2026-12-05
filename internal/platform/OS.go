package platform

import (
	"fmt"
	"runtime"
)

// OS is a platform key used in the manifest.
type OS string

const (
	MacOS OS = "macos"
	Linux OS = "linux"
)

// Current returns the manifest key for the running operating system.
func Current() (OS, error) {
	switch runtime.GOOS {
	case "darwin":
		return MacOS, nil
	case "linux":
		return Linux, nil
	default:
		return "", fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}
