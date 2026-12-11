package apply

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/mp-lb/fitout/internal/graph"
	"github.com/mp-lb/fitout/internal/kinds"
	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/mp-lb/fitout/internal/platform"
	"github.com/mp-lb/fitout/internal/state"
)

// PlanInstall builds the plan for bringing layers up. It asks every question
// it needs before returning.
func PlanInstall(m *manifest.Manifest, os platform.OS, reg *kinds.Registry, opts Options) (*Plan, error) {
	plan := &Plan{Verb: "install", Restart: m.Restart}
	layers, err := forThisHardware(m.LayersFor(os), opts.Store)
	if err != nil {
		return nil, err
	}
	byID := map[string]*manifest.Layer{}
	for _, l := range layers {
		byID[l.ID] = l
	}
	if os == platform.Linux && len(m.LegacyTools) > 0 {
		plan.Notes = append(plan.Notes, "tools: is a list of Homebrew formulae, used on macOS only. On Linux, move them to mise layers (tools: { rg: { mise: ripgrep } }).")
	}

	steps, err := resolveKinds(layers, os, reg)
	if err != nil {
		return nil, err
	}
	chosen, err := choose(layers, opts, &plan.Notes)
	if err != nil {
		return nil, err
	}

	// What this run is about.
	want := map[string]string{} // id -> note
	for _, l := range layers {
		if chosen[l.ID] && (len(opts.Only) == 0 || matches(l.ID, l.AllTags(), opts.Only)) {
			want[l.ID] = ""
		} else if namedByID(l.ID, opts.Only) {
			want[l.ID] = ""
		}
	}
	// Plus everything they need.
	for changed := true; changed; {
		changed = false
		for id := range want {
			for _, n := range byID[id].Needs {
				if _, ok := byID[n]; !ok {
					return nil, fmt.Errorf("%s needs %s, which is not used on %s", id, n, os)
				}
				if _, ok := want[n]; !ok {
					want[n] = "needed by " + id
					changed = true
				}
			}
		}
	}
	// Minus skipped layers and everything that needs them.
	for changed := true; changed; {
		changed = false
		for id := range want {
			l := byID[id]
			if matches(id, l.AllTags(), opts.Skip) {
				delete(want, id)
				changed = true
				continue
			}
			for _, n := range l.Needs {
				if _, ok := want[n]; !ok {
					plan.Notes = append(plan.Notes, fmt.Sprintf("Skipping %s: it needs %s, which this run skips.", id, n))
					delete(want, id)
					changed = true
					break
				}
			}
		}
	}

	var ids []string
	needs := map[string][]string{}
	for _, l := range layers {
		if _, ok := want[l.ID]; ok {
			ids = append(ids, l.ID)
			needs[l.ID] = l.Needs
		}
	}
	order, err := graph.Sort(ids, needs, func(id string) int { return rank(byID[id], steps[id]) })
	if err != nil {
		return nil, err
	}

	answers, err := loadInputs(opts.InputsPath)
	if err != nil {
		return nil, err
	}
	for _, id := range order {
		l := byID[id]
		step, ok := steps[id]
		if !ok {
			plan.Manual = append(plan.Manual, l)
			continue
		}
		step.Note = want[id]
		if err := decide(step, opts); err != nil {
			return nil, err
		}
		if err := replaceIfChanged(step, reg, fillInputs(step.Params, m.Inputs, answers), opts); err != nil {
			return nil, err
		}
		if step.Action == ActUp && kinds.IsOneWay(step.Kind) {
			plan.Notes = append(plan.Notes, fmt.Sprintf("%s is one-way: uninstall won't undo it.", id))
		}
		plan.Steps = append(plan.Steps, step)
	}
	if err := resolveInputs(plan, m.Inputs, opts); err != nil {
		return nil, err
	}
	return plan, nil
}

// resolveKinds finds every automated layer's kind and checks its parameters,
// reporting all problems at once. Layers with no kind here are manual.
func resolveKinds(layers []*manifest.Layer, os platform.OS, reg *kinds.Registry) (map[string]*Step, error) {
	steps := map[string]*Step{}
	var errs []error
	ofKind := map[string][]string{} // kind name -> layer ids
	for _, l := range layers {
		if spec := l.SpecFor(os); spec != nil {
			ofKind[spec.Kind] = append(ofKind[spec.Kind], l.ID)
		}
	}
	for _, l := range layers {
		spec := l.SpecFor(os)
		if spec == nil {
			continue
		}
		kind, params, err := reg.ForSpec(spec)
		if err == nil {
			err = addKindNeeds(l, kind, ofKind)
		}
		if err == nil {
			params, err = kinds.CheckParams(kind, params)
		}
		if err == nil && !supports(kind, os) {
			err = fmt.Errorf("kind %s does not work on %s", kind.Name(), os)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", l.ID, err))
			continue
		}
		steps[l.ID] = &Step{
			ID: l.ID, Label: l.Label(), Section: l.Section, Tags: l.AllTags(),
			Kind: kind, Custom: !reg.Builtin(spec.Kind), Params: params,
			Needs: l.Needs, Cleanup: l.Cleanup, Owns: l.Owns, Finish: l.Finish, Restart: l.Restart,
		}
	}
	return steps, errors.Join(errs...)
}

// addKindNeeds adds the layers a layer's kind builds on to its needs: a
// mise-tool layer needs the manifest's mise layer.
func addKindNeeds(l *manifest.Layer, kind kinds.Kind, ofKind map[string][]string) error {
	for _, k := range kind.Needs() {
		ids := ofKind[k]
		if len(ids) == 0 {
			return fmt.Errorf("kind %s needs a layer of kind %s; add one (%s: { kind: %s })", kind.Name(), k, k, k)
		}
		for _, id := range ids {
			if id != l.ID && !contains(l.Needs, id) {
				l.Needs = append(l.Needs, id)
			}
		}
	}
	return nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// decide sets a step's action from what is recorded and what is on the
// machine, asking about updates.
func decide(step *Step, opts Options) error {
	rec, recorded, err := opts.Store.Load(step.ID)
	if err != nil {
		return err
	}
	ctx := &kinds.Context{Layer: step.ID, Name: step.Label, Params: step.Params,
		State: opts.Store.LayerDir(step.ID), Meta: opts.Store.MetaDir(step.ID),
		Shared: opts.Store.SharedDir(step.Kind.Name()), Out: opts.Out, ManifestDir: manifestDir(opts)}
	st, err := step.Kind.Status(ctx)
	if err != nil {
		return err
	}
	switch {
	case recorded && rec.Status == state.Partial:
		step.Action, step.Note = ActUp, joinNote(step.Note, "finishing an interrupted run")
	case recorded && namedByID(step.ID, opts.Reinstall):
		step.Action = ActReinstall
	case recorded && st.Available != "" && st.Available != st.Version:
		step.Action, step.Note = ActSkip, fmt.Sprintf("up (%s; %s available)", st.Version, st.Available)
		if opts.Yes || ask(opts, fmt.Sprintf("%s: update %s to %s? [Y/n] ", step.Label, st.Version, st.Available), true) {
			step.Action, step.Note = ActUpdate, st.Version+" → "+st.Available
		}
	case recorded:
		step.Action, step.Note = ActSkip, "already up"
	case st.Present && step.Kind.Name() == "sh":
		step.Action, step.Note = ActSkip, "check passes: already done outside Fitout"
	case st.Present && step.Kind.Name() != "user":
		step.Action, step.Note = ActSkip, "installed outside Fitout, so not managed"
	default:
		step.Action = ActUp
	}
	return nil
}

// rank puts manual steps first; otherwise file order decides.
// rank puts manual steps that need nothing (a download) first, so they're
// done before the unattended run. A user step that needs other layers (a login
// with a CLI installed earlier) keeps its place in the manifest, so putting it
// last makes it the end of the run.
func rank(_ *manifest.Layer, s *Step) int {
	if s == nil || (s.Kind.Name() == "user" && len(s.Needs) == 0) {
		return -1
	}
	return 0
}

func supports(k kinds.Kind, os platform.OS) bool {
	ps := k.Platforms()
	if len(ps) == 0 {
		return true
	}
	for _, p := range ps {
		if p == os {
			return true
		}
	}
	return false
}

func joinNote(a, b string) string {
	return strings.Trim(a+"; "+b, "; ")
}

// replaceIfChanged plans a layer that's up for replacing when the manifest
// changed it since: its kind, or a parameter (inputs filled with saved
// answers). Down runs from the record, so the old version is undone exactly
// before the new one comes up. A reinstall of a changed layer is a replace
// too: reinstalling as the manifest now says would leave what was removed
// from it behind. A one-way layer can't go down, so it's run again instead.
func replaceIfChanged(step *Step, reg *kinds.Registry, params map[string]string, opts Options) error {
	// A manual step's parameters are its message and check: editing them
	// shouldn't ask again.
	if (step.Action != ActSkip && step.Action != ActUpdate && step.Action != ActReinstall) || step.Kind.Name() == "user" {
		return nil
	}
	rec, recorded, err := opts.Store.Load(step.ID)
	if err != nil || !recorded || rec.Status != state.Up {
		return err
	}
	what := changes(rec, step, params)
	if what == "" {
		return nil
	}
	note := "changed in the manifest: " + what
	if kinds.IsOneWay(step.Kind) {
		if step.Action == ActSkip {
			step.Action = ActUpdate
		}
		step.Note = note
		return nil
	}
	kind, err := reg.ForRecord(rec.Kind, rec.Custom, opts.Store.MetaDir(rec.ID))
	if err != nil {
		return fmt.Errorf("%s: %w", rec.ID, err)
	}
	old := &Step{ID: rec.ID, Label: label(rec), Section: rec.Section, Tags: rec.Tags, Action: ActDown,
		Kind: kind, Custom: rec.Custom, Params: rec.Params, Needs: rec.Needs, Owns: rec.Owns}
	for _, c := range rec.Cleanup {
		if p := paths.Expand(c); exists(p) {
			old.Cleanup = append(old.Cleanup, p)
		}
	}
	old.Safe, _ = newOwned(kinds.OwnsOf(kind, rec.Params, rec.Owns).Safe, opts, rec.ID)
	step.Action, step.Note, step.Old = ActReplace, note, old
	return nil
}

// changes names what differs between a record and the manifest's layer, or
// is "" when nothing does.
func changes(rec *state.Record, step *Step, params map[string]string) string {
	if rec.Kind != step.Kind.Name() || rec.Custom != step.Custom {
		return "kind " + rec.Kind + " → " + step.Kind.Name()
	}
	var keys []string
	for k, v := range params {
		if rec.Params[k] != v {
			keys = append(keys, k)
		}
	}
	for k := range rec.Params {
		if _, ok := params[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return strings.Join(keys, ", ")
}
