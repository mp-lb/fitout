package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultManifestIsTheOneLastInstalledFrom(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FITOUT_STATE_DIR", filepath.Join(dir, "state"))
	t.Setenv("FITOUT_FILE", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	if got, want := DefaultManifest(), filepath.Join(dir, "config", "fitout", "fitout.yaml"); got != want {
		t.Fatalf("before: %s, want %s", got, want)
	}
	manifest := filepath.Join(dir, "ws", "fitout.yaml")
	if err := os.MkdirAll(filepath.Dir(manifest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, []byte("layers: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RememberManifest(manifest); err != nil {
		t.Fatal(err)
	}
	if got := DefaultManifest(); got != manifest {
		t.Fatalf("after: %s, want %s", got, manifest)
	}
	t.Setenv("FITOUT_FILE", "/elsewhere.yaml")
	if got := DefaultManifest(); got != "/elsewhere.yaml" {
		t.Fatalf("FITOUT_FILE should win: %s", got)
	}
}
