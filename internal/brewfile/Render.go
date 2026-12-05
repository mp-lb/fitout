package brewfile

import (
	"strconv"
	"strings"

	"github.com/mp-lb/fitout/internal/manifest"
)

// Render writes a Brewfile with one line per tool and app method. Values are
// validated by the manifest package, so plain double quoting is safe.
func Render(tools []string, methods []manifest.Method) string {
	var b strings.Builder
	for _, tool := range tools {
		b.WriteString("brew " + strconv.Quote(tool) + "\n")
	}
	for _, m := range methods {
		b.WriteString(Line(m) + "\n")
	}
	return b.String()
}

// Line returns the Brewfile line for one method.
func Line(m manifest.Method) string {
	switch {
	case m.Cask != "":
		return "cask " + strconv.Quote(m.Cask)
	case m.Brew != "":
		return "brew " + strconv.Quote(m.Brew)
	default:
		line := "flatpak " + strconv.Quote(m.Flatpak)
		if m.Remote != "" {
			line += ", remote: " + strconv.Quote(m.Remote)
		}
		if m.RemoteURL != "" {
			line += ", url: " + strconv.Quote(m.RemoteURL)
		}
		return line
	}
}
