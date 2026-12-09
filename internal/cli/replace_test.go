package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// install runs `fitout install --all --yes` on a manifest in a temp state.
func install(t *testing.T, manifest string, args ...string) string {
	t.Helper()
	cmd := NewRootCommand("test")
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{"install", "-f", manifest, "--all", "--yes"}, args...))
	if err := cmd.Execute(); err != nil {
		t.Fatalf("install: %v\n%s", err, out.String())
	}
	return out.String()
}

func TestAChangedLayerIsReplaced(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FITOUT_STATE_DIR", filepath.Join(dir, "state"))
	t.Setenv("FITOUT_FILE", "")
	t.Setenv("HOME", dir)
	manifest := filepath.Join(dir, "fitout.yaml")
	write := func(name string) {
		layer := "layers:\n  note:\n    kind: sh\n    up: echo hi > " + dir + "/" + name + "\n    down: rm -f " + dir + "/" + name + "\n" +
			"  same:\n    kind: sh\n    up: touch " + dir + "/same\n    down: rm -f " + dir + "/same\n"
		if err := os.WriteFile(manifest, []byte(layer), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a")
	install(t, manifest)
	if _, err := os.Stat(filepath.Join(dir, "a")); err != nil {
		t.Fatal("a not created")
	}

	if out := install(t, manifest); !strings.Contains(out, "Nothing to do") {
		t.Fatalf("unchanged manifest should do nothing:\n%s", out)
	}

	write("b")
	out := install(t, manifest)
	if !strings.Contains(out, "replace") || !strings.Contains(out, "changed in the manifest: down, up") {
		t.Fatalf("want a replace of note:\n%s", out)
	}
	if strings.Contains(out, "replace  same") || strings.Contains(out, "replace same") {
		t.Fatalf("unchanged layer replaced:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "a")); !os.IsNotExist(err) {
		t.Fatal("old version not taken down: a still exists")
	}
	if _, err := os.Stat(filepath.Join(dir, "b")); err != nil {
		t.Fatal("new version not up: no b")
	}
	if out := install(t, manifest); !strings.Contains(out, "Nothing to do") {
		t.Fatalf("after replacing, nothing should be left to do:\n%s", out)
	}
}
