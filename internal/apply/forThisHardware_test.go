package apply

import (
	"fmt"
	"testing"

	"github.com/mp-lb/fitout/internal/hardware/hardwaretest"
	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/state"
)

func TestForThisHardware(t *testing.T) {
	hardwaretest.Fake(t, [3]string{"0x10de", "0x2788", "0x030000"})
	m, err := manifest.Parse([]byte(`
layers:
  signal: { flatpak: org.signal.Signal }
  nvidia: { kind: package, names: a, hardware: { vendor: 10de, class: "03" } }
  amd: { kind: package, names: b, hardware: { vendor: "1002" } }
  old-card: { kind: package, names: c, hardware: { vendor: "1234" } }
`))
	if err != nil {
		t.Fatal(err)
	}
	store := state.Store{Root: t.TempDir()}
	if err := store.Save(&state.Record{ID: "old-card", Kind: "package", Status: state.Up}); err != nil {
		t.Fatal(err)
	}
	layers, err := forThisHardware(m.Layers, store)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, l := range layers {
		ids = append(ids, l.ID)
	}
	if got := fmt.Sprint(ids); got != "[signal nvidia old-card]" {
		t.Fatalf("got %s", got)
	}
}
