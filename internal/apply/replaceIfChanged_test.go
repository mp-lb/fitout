package apply

import (
	"testing"

	"github.com/mp-lb/fitout/internal/kinds"
	"github.com/mp-lb/fitout/internal/state"
)

func TestReplaceIfChanged(t *testing.T) {
	cases := []struct {
		action  Action
		params  string
		want    Action
		comment string
	}{
		{ActSkip, "b", ActReplace, "changed, already up"},
		{ActUpdate, "b", ActReplace, "changed, with an update"},
		{ActReinstall, "b", ActReplace, "changed, named in --reinstall"},
		{ActReinstall, "a", ActReinstall, "unchanged reinstall"},
		{ActSkip, "a", ActSkip, "unchanged"},
		{ActUp, "b", ActUp, "finishing an interrupted run"},
	}
	for _, c := range cases {
		store := state.Store{Root: t.TempDir()}
		rec := &state.Record{ID: "x", Kind: "flatpak", Status: state.Up, Params: map[string]string{"app": "a"}}
		if err := store.Save(rec); err != nil {
			t.Fatal(err)
		}
		params := map[string]string{"app": c.params}
		step := &Step{ID: "x", Action: c.action, Kind: kinds.Flatpak{}, Params: params}
		if err := replaceIfChanged(step, kinds.NewRegistry(nil, ""), params, Options{Store: store}); err != nil {
			t.Fatal(err)
		}
		if step.Action != c.want {
			t.Errorf("%s: got %s, want %s", c.comment, step.Action, c.want)
		}
		if c.want == ActReplace && (step.Old == nil || step.Old.Params["app"] != "a") {
			t.Errorf("%s: old step should take down the recorded layer", c.comment)
		}
	}
}
