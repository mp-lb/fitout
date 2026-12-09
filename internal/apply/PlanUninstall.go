package apply

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mp-lb/fitout/internal/appdata"
	"github.com/mp-lb/fitout/internal/graph"
	"github.com/mp-lb/fitout/internal/kinds"
	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/paths"
	"github.com/mp-lb/fitout/internal/state"
)

// PlanUninstall builds the plan for taking layers down. It works from the
// records, so layers no longer in the manifest still go down. m may be nil.
func PlanUninstall(m *manifest.Manifest, reg *kinds.Registry, opts Options) (*Plan, error) {
	plan := &Plan{Verb: "uninstall", Restart: m.Restart}
	records, err := opts.Store.List()
	if err != nil {
		return nil, err
	}
	byID := map[string]*state.Record{}
	for _, r := range records {
		byID[r.ID] = r
	}
	tagsOf := func(r *state.Record) []string { return append([]string{r.Kind}, r.Tags...) }

	targets := map[string]string{}
	for _, r := range records {
		if (len(opts.Only) == 0 || matches(r.ID, tagsOf(r), opts.Only)) && !matches(r.ID, tagsOf(r), opts.Skip) {
			targets[r.ID] = ""
		}
	}
	// Whatever needs a target goes down first.
	for changed := true; changed; {
		changed = false
		for _, r := range records {
			if _, ok := targets[r.ID]; ok || matches(r.ID, tagsOf(r), opts.Skip) {
				continue
			}
			for _, n := range r.Needs {
				if _, ok := targets[n]; ok {
					targets[r.ID] = "needs " + n
					changed = true
					break
				}
			}
		}
	}
	// One-way layers aren't undone: they stay up, and say how to undo by hand.
	for _, r := range records {
		if _, ok := targets[r.ID]; !ok {
			continue
		}
		kind, err := reg.ForRecord(r.Kind, r.Custom, opts.Store.MetaDir(r.ID))
		if err != nil || !kinds.IsOneWay(kind) {
			continue
		}
		delete(targets, r.ID)
		plan.Notes = append(plan.Notes, oneWayNote(r.ID, opts))
	}
	// Whatever a layer staying up needs stays up too.
	for changed := true; changed; {
		changed = false
		for _, r := range records {
			if _, ok := targets[r.ID]; ok {
				continue
			}
			for _, n := range r.Needs {
				if _, ok := targets[n]; ok {
					delete(targets, n)
					plan.Notes = append(plan.Notes, fmt.Sprintf("Keeping %s: %s needs it and stays up.", n, r.ID))
					changed = true
				}
			}
		}
	}

	var ids []string
	needs := map[string][]string{}
	for _, r := range records {
		if _, ok := targets[r.ID]; ok {
			ids = append(ids, r.ID)
			needs[r.ID] = r.Needs
		}
	}
	order, err := graph.Sort(ids, needs, func(string) int { return 0 })
	if err != nil {
		return nil, err
	}
	found := map[*Step][]string{}
	for i := len(order) - 1; i >= 0; i-- {
		r := byID[order[i]]
		kind, err := reg.ForRecord(r.Kind, r.Custom, opts.Store.MetaDir(r.ID))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", r.ID, err)
		}
		step := &Step{ID: r.ID, Label: label(r), Section: r.Section, Tags: r.Tags, Action: ActDown,
			Note: targets[r.ID], Kind: kind, Custom: r.Custom, Params: r.Params, Needs: r.Needs, Owns: r.Owns}
		for _, c := range r.Cleanup {
			if p := paths.Expand(c); exists(p) {
				step.Cleanup = append(step.Cleanup, p)
			}
		}
		step.Safe, _ = newOwned(kinds.OwnsOf(kind, r.Params, r.Owns).Safe, opts, r.ID)
		found[step] = appDataFound(r, step, kind, opts)
		plan.Steps = append(plan.Steps, step)
	}
	askAppData(plan, found, opts)

	if m != nil && len(opts.Only) == 0 && len(opts.Skip) == 0 {
		for _, j := range m.Junk {
			if p := paths.Expand(j); exists(p) {
				plan.Junk = append(plan.Junk, p)
			}
		}
	}
	return plan, nil
}

// appDataFound lists runtime data that appeared since the layer went up and
// that down leaves: the kind's new data paths (see kinds.Owns), and new
// entries in the usual app-data folders named after the layer's id or
// package. Display names aren't used: their words ("System", "the") match
// unrelated folders.
func appDataFound(r *state.Record, step *Step, kind kinds.Kind, opts Options) []string {
	words := []string{r.ID}
	for _, key := range []string{"id", "package", "tool"} {
		if v := r.Params[key]; v != "" {
			words = append(words, v[strings.LastIndexAny(v, "./@:")+1:])
		}
	}
	own := kinds.OwnsOf(kind, r.Params, r.Owns)
	data, _ := newOwned(own.Data, opts, r.ID)
	// A kind that declares owned paths has said where its data lives; the
	// name scan is only the fallback for kinds that don't (it also finds files
	// the kind's own down removes).
	var found []string
	if len(own.Safe)+len(own.Data) == 0 {
		found = appdata.New(filepath.Join(opts.Store.MetaDir(r.ID), "app-data-before.txt"), words)
	}
	found = append(minusList(found, data), data...)
	found = minusList(found, step.Cleanup)
	return minusList(found, own.Safe)
}

// askAppData asks once, for the whole run, whether to delete the runtime
// data down leaves. Never with --yes; default no.
func askAppData(plan *Plan, found map[*Step][]string, opts Options) {
	var any bool
	for _, st := range plan.Steps {
		if len(found[st]) > 0 {
			any = true
		}
	}
	if !any {
		return
	}
	if opts.Yes || opts.DryRun || !opts.Interactive {
		for _, st := range plan.Steps {
			if f := found[st]; len(f) > 0 {
				st.Note = joinNote(st.Note, fmt.Sprintf("app data kept: %s", strings.Join(tildeAll(f), ", ")))
			}
		}
		return
	}
	width := 0
	for _, st := range plan.Steps {
		if len(found[st]) > 0 && len(st.ID) > width {
			width = len(st.ID)
		}
	}
	fmt.Fprintln(opts.Out, "Uninstall keeps files these apps made while installed (history, settings, logins):")
	for _, st := range plan.Steps {
		for _, f := range found[st] {
			fmt.Fprintf(opts.Out, "  %-*s  %s\n", width, st.ID, paths.Tilde(f))
		}
	}
	if !ask(opts, "Delete these too? [y/N] ", false) {
		return
	}
	for _, st := range plan.Steps {
		st.AppData = found[st]
	}
}

// oneWayNote says a one-way layer stays, with the kind's undo hint if up
// wrote one (undo.txt in the layer's state folder).
func oneWayNote(id string, opts Options) string {
	note := fmt.Sprintf("Leaving %s: it's one-way, so uninstall doesn't undo it.", id)
	if hint, err := os.ReadFile(filepath.Join(opts.Store.LayerDir(id), "undo.txt")); err == nil && len(strings.TrimSpace(string(hint))) > 0 {
		note += " To undo it by hand: " + strings.TrimSpace(string(hint))
	}
	return note
}

func tildeAll(list []string) []string {
	out := make([]string, len(list))
	for i, p := range list {
		out[i] = paths.Tilde(p)
	}
	return out
}

func label(r *state.Record) string {
	if r.Name != "" {
		return r.Name
	}
	return r.ID
}

func minusList(a, b []string) []string {
	drop := toSet(b)
	var out []string
	for _, x := range a {
		if !drop[x] {
			out = append(out, x)
		}
	}
	return out
}
