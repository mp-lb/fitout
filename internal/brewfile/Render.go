package brewfile

import (
	"strconv"
	"strings"

	"github.com/mp-lb/fitout/internal/manifest"
)

// Render writes a Brewfile for CLI tools and Homebrew app methods (casks and
// formulae). Values are validated by the manifest package, so plain double
// quoting is safe. Flatpaks are installed by the flatpak package instead.
func Render(tools []string, methods []manifest.Method) string {
	var b strings.Builder
	for _, tool := range tools {
		b.WriteString("brew " + strconv.Quote(tool) + "\n")
	}
	for _, m := range methods {
		switch {
		case m.Cask != "":
			b.WriteString("cask " + strconv.Quote(m.Cask) + "\n")
		case m.Brew != "":
			b.WriteString("brew " + strconv.Quote(m.Brew) + "\n")
		}
	}
	return b.String()
}
