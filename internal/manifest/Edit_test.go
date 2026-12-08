package manifest

import (
	"strings"
	"testing"
)

func TestAddAndRemoveLayerKeepComments(t *testing.T) {
	src := []byte("# my apps\napps:\n  signal: # chat\n    name: Signal\n    url: https://signal.org\n    linux: { flatpak: org.signal.Signal }\n")
	type entry struct {
		Name  string            `yaml:"name"`
		URL   string            `yaml:"url"`
		Linux map[string]string `yaml:"linux"`
	}
	out, err := AddLayer(src, "pinta", entry{"Pinta", "https://pinta.dev", map[string]string{"flatpak": "com.github.PintaProject.Pinta"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "# my apps") || !strings.Contains(string(out), "pinta:") {
		t.Fatalf("got:\n%s", out)
	}
	if _, err := AddLayer(out, "pinta", entry{}); err == nil {
		t.Fatal("duplicate accepted")
	}
	out, err = RemoveLayer(out, "signal")
	if err != nil {
		t.Fatal(err)
	}
	m, err := Parse(out)
	if err != nil || m.Layer("signal") != nil || m.Layer("pinta") == nil {
		t.Fatalf("after remove: %v\n%s", err, out)
	}
}
