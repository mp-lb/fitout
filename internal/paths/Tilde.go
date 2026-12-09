package paths

import "strings"

// Tilde shows a path under the home folder as ~/..., for messages.
func Tilde(path string) string {
	home := Home()
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+"/") {
		return "~" + path[len(home):]
	}
	return path
}
