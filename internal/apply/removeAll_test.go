package apply

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveAllReadOnlyTree(t *testing.T) {
	root := filepath.Join(t.TempDir(), "go")
	dir := filepath.Join(root, "pkg", "mod", "x@v1")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package x"), 0o444); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{dir, filepath.Dir(dir)} {
		if err := os.Chmod(d, 0o555); err != nil {
			t.Fatal(err)
		}
	}
	if err := removeAll(root); err != nil {
		t.Fatalf("removeAll: %v", err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("still there: %v", err)
	}
}
