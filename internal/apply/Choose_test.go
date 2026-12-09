package apply

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/selection"
)

func chooseFixture(t *testing.T) []*manifest.Layer {
	t.Helper()
	m, err := manifest.Parse([]byte(`
layers:
  app-download: { kind: user, msg: Download it }
  app: { kind: sh, up: "true", down: "true", needs: [app-download] }
  blender: { flatpak: org.blender.Blender }
  signal: { flatpak: org.signal.Signal }
`))
	if err != nil {
		t.Fatal(err)
	}
	return m.Layers
}

func TestChooseNeverAsksAboutNeededManualSteps(t *testing.T) {
	path := filepath.Join(t.TempDir(), "selection.yaml")
	saved := &selection.Selection{}
	saved.Record([]string{"app", "blender", "signal"}, []string{"app"})
	if err := saved.Save(path); err != nil {
		t.Fatal(err)
	}
	var notes []string
	chosen, err := choose(chooseFixture(t), Options{SelectionPath: path, Yes: true}, &notes)
	if err != nil {
		t.Fatal(err)
	}
	if !chosen["app"] || chosen["app-download"] {
		t.Fatalf("chosen: %v", chosen)
	}
	all := strings.Join(notes, "\n")
	if strings.Contains(all, "app-download") {
		t.Fatalf("download step offered or noted: %s", all)
	}
	if !strings.Contains(all, "Declined on this computer: blender, signal.") {
		t.Fatalf("declined apps not named: %s", all)
	}
}

func TestChooseRecordsLayersNamedInOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "selection.yaml")
	saved := &selection.Selection{}
	saved.Record([]string{"app", "blender", "signal"}, []string{"app"})
	if err := saved.Save(path); err != nil {
		t.Fatal(err)
	}
	var notes []string
	if _, err := choose(chooseFixture(t), Options{SelectionPath: path, Yes: true, Only: []string{"blender"}}, &notes); err != nil {
		t.Fatal(err)
	}
	got, _, err := selection.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got.Chosen, ",") != "app,blender" || strings.Join(got.Declined, ",") != "signal" {
		t.Fatalf("saved: %+v", got)
	}
}
