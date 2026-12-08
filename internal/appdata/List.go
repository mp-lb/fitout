package appdata

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/mp-lb/fitout/internal/paths"
)

// List returns the top-level entries of the folders where apps keep their
// data, so a layer's down can offer what appeared since its up.
func List() []string {
	home := paths.Home()
	dirs := []string{
		filepath.Join(home, ".config"),
		filepath.Join(home, ".cache"),
		filepath.Join(home, ".local", "share"),
		filepath.Join(home, ".local", "state"),
		filepath.Join(home, ".var", "app"),
		filepath.Join(home, "Library", "Application Support"),
		filepath.Join(home, "Library", "Caches"),
	}
	var out []string
	for _, d := range dirs {
		entries, _ := os.ReadDir(d)
		for _, e := range entries {
			out = append(out, filepath.Join(d, e.Name()))
		}
	}
	entries, _ := os.ReadDir(home)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			out = append(out, filepath.Join(home, e.Name()))
		}
	}
	sort.Strings(out)
	return out
}

// Snapshot writes List to path.
func Snapshot(path string) error {
	return os.WriteFile(path, []byte(strings.Join(List(), "\n")+"\n"), 0o644)
}

// New returns entries that exist now but not in the snapshot at path and
// whose name contains one of words (case ignored). Never Fitout's own state
// or anything under ~/.claude.
func New(path string, words []string) []string {
	before := map[string]bool{}
	if f, err := os.Open(path); err == nil {
		s := bufio.NewScanner(f)
		for s.Scan() {
			before[s.Text()] = true
		}
		f.Close()
	} else {
		return nil
	}
	var pattern []string
	for _, w := range words {
		if len(w) >= 3 {
			pattern = append(pattern, regexp.QuoteMeta(strings.ToLower(w)))
		}
	}
	if len(pattern) == 0 {
		return nil
	}
	match := regexp.MustCompile(strings.Join(pattern, "|"))
	var out []string
	for _, p := range List() {
		name := strings.ToLower(filepath.Base(p))
		if before[p] || !match.MatchString(name) || name == "fitout" || strings.HasPrefix(name, ".claude") {
			continue
		}
		out = append(out, p)
	}
	return out
}
