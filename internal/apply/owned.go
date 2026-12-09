package apply

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/mp-lb/fitout/internal/journal"
	"github.com/mp-lb/fitout/internal/kinds"
)

// ownsBefore is the file listing which of a layer's owned paths existed
// before its first up. Its absence means nothing was recorded (a record from
// before owns), and then down deletes nothing on that basis.
func ownsBefore(opts Options, id string) string {
	return filepath.Join(opts.Store.MetaDir(id), "owns-before.txt")
}

// recordOwned notes, once, which owned paths already exist.
func recordOwned(s *Step, opts Options) error {
	file := ownsBefore(opts, s.ID)
	if exists(file) {
		return nil
	}
	own := kinds.OwnsOf(s.Kind, s.Params, s.Owns)
	var lines []string
	for _, p := range append(append([]string{}, own.Safe...), own.Data...) {
		if exists(p) {
			lines = append(lines, p)
		}
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
}

// newOwned returns the paths in list that exist now but didn't before up.
// ok is false when nothing was recorded at up.
func newOwned(list []string, opts Options, id string) (out []string, ok bool) {
	data, err := os.ReadFile(ownsBefore(opts, id))
	if err != nil {
		return nil, false
	}
	before := toSet(strings.Split(strings.TrimSpace(string(data)), "\n"))
	for _, p := range list {
		if !before[p] && exists(p) {
			out = append(out, p)
		}
	}
	return out, true
}

// removeSafe deletes the layer's safe owned paths that appeared since up.
func removeSafe(s *Step, opts Options, r *journal.Runner) error {
	found, _ := newOwned(kinds.OwnsOf(s.Kind, s.Params, s.Owns).Safe, opts, s.ID)
	var first error
	for _, p := range found {
		e := removeAll(p)
		r.Log("rm -rf "+journal.Quote([]string{p}), e)
		if e != nil && first == nil {
			first = e
		}
	}
	return first
}
