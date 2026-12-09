package apply

import (
	"io/fs"
	"os"
	"path/filepath"
)

// removeAll is os.RemoveAll that also deletes read-only trees, such as Go's
// module cache, which marks its folders read-only on purpose. Only the owner's
// write bit is added, and only when the first try fails.
func removeAll(path string) error {
	err := os.RemoveAll(path)
	if err == nil || !os.IsPermission(err) {
		return err
	}
	_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, walkErr error) error {
		if d != nil && d.IsDir() {
			if info, e := d.Info(); e == nil {
				_ = os.Chmod(p, info.Mode().Perm()|0o700)
			}
		}
		return nil
	})
	return os.RemoveAll(path)
}
