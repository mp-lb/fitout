package apply

import (
	"bufio"
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mp-lb/fitout/internal/manifest"
)

func TestResolveInputsAsksOnceSavesAndFills(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inputs.yaml")
	inputs := []manifest.Input{
		{ID: "git-name", Ask: "Name for git commits"},
		{ID: "host", Ask: "Device name", Default: "box"},
		{ID: "unused", Ask: "Never needed"},
	}
	plan := func() *Plan {
		return &Plan{Steps: []*Step{
			{ID: "git", Action: ActUp, Params: map[string]string{"set": "user.name {git-name}\nx {not-an-input}"}},
			{ID: "name", Action: ActUp, Params: map[string]string{"name": "{host}"}},
			{ID: "done", Action: ActSkip, Params: map[string]string{"v": "{unused}"}},
		}}
	}
	var out bytes.Buffer
	p := plan()
	opts := Options{InputsPath: path, Interactive: true, Out: &out, In: bufio.NewReader(strings.NewReader("Ada\n\n"))}
	if err := resolveInputs(p, inputs, opts); err != nil {
		t.Fatal(err)
	}
	if got := p.Steps[0].Params["set"]; got != "user.name Ada\nx {not-an-input}" {
		t.Fatalf("filled: %q", got)
	}
	if got := p.Steps[1].Params["name"]; got != "box" {
		t.Fatalf("default not used: %q", got)
	}
	if strings.Contains(out.String(), "Never needed") {
		t.Fatalf("asked for an input no running step uses:\n%s", out.String())
	}

	// A later run uses the saved answers and asks nothing, even with --yes.
	p = plan()
	if err := resolveInputs(p, inputs, Options{InputsPath: path, Yes: true}); err != nil {
		t.Fatal(err)
	}
	if p.Steps[0].Params["set"] != "user.name Ada\nx {not-an-input}" {
		t.Fatalf("saved answer not used: %q", p.Steps[0].Params["set"])
	}
}

func TestResolveInputsWithYesAndNoAnswerFails(t *testing.T) {
	p := &Plan{Steps: []*Step{{ID: "git", Action: ActUp, Params: map[string]string{"set": "{git-name}"}}}}
	err := resolveInputs(p, []manifest.Input{{ID: "git-name", Ask: "Name"}}, Options{InputsPath: filepath.Join(t.TempDir(), "i.yaml"), Yes: true})
	if err == nil || !strings.Contains(err.Error(), "git-name") {
		t.Fatalf("want an error naming git-name, got %v", err)
	}
}
