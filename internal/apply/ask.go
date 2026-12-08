package apply

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ask asks a yes/no question; an empty answer means def.
func ask(opts Options, question string, def bool) bool {
	if !opts.Interactive || opts.In == nil {
		return def
	}
	fmt.Fprint(opts.Out, question)
	answer, _ := opts.In.ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))
	if answer == "" {
		return def
	}
	return strings.HasPrefix(answer, "y")
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// manifestDir is the manifest's folder, for kinds that read files beside it.
func manifestDir(opts Options) string {
	abs, err := filepath.Abs(opts.ManifestPath)
	if err != nil {
		return filepath.Dir(opts.ManifestPath)
	}
	return filepath.Dir(abs)
}
