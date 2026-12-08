package apply

import (
	"fmt"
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
	plan := &Plan{Verb: "uninstall"}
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
	for i := len(order) - 1; i >= 0; i-- {
		r := byID[order[i]]
		kind, err := reg.ForRecord(r.Kind, r.Custom, opts.Store.MetaDir(r.ID))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", r.ID, err)
		}
		step := &Step{ID: r.ID, Label: label(r), Section: r.Section, Tags: r.Tags, Action: ActDown,
			Note: targets[r.ID], Kind: kind, Custom: r.Custom, Params: r.Params, Needs: r.Needs}
		for _, c := range r.Cleanup {
			if p := paths.Expand(c); exists(p) {
				step.Cleanup = append(step.Cleanup, p)
			}
		}
		step.AppData = offerAppData(r, step, opts)
		plan.Steps = append(plan.Steps, step)
	}

	if m != nil && len(opts.Only) == 0 && len(opts.Skip) == 0 {
		for _, j := range m.Junk {
			if p := paths.Expand(j); exists(p) {
				plan.Junk = append(plan.Junk, p)
			}
		}
	}
	return plan, nil
}

// offerAppData finds runtime data that appeared since the layer went up and
// asks whether to delete it too. Never with --yes; default no.
func offerAppData(r *state.Record, step *Step, opts Options) []string {
	words := append([]string{r.ID}, strings.Fields(r.Name)...)
	for _, key := range []string{"id", "package", "tool"} {
		if v := r.Params[key]; v != "" {
			words = append(words, v[strings.LastIndexAny(v, "./@:")+1:])
		}
	}
	found := appdata.New(filepath.Join(opts.Store.MetaDir(r.ID), "app-data-before.txt"), words)
	found = minusList(found, step.Cleanup)
	if len(found) == 0 {
		return nil
	}
	if opts.Yes || opts.DryRun || !opts.Interactive {
		step.Note = joinNote(step.Note, fmt.Sprintf("app data kept: %s", strings.Join(found, ", ")))
		return nil
	}
	fmt.Fprintf(opts.Out, "%s: app data created since it went up:\n", step.Label)
	for _, f := range found {
		fmt.Fprintf(opts.Out, "  %s\n", f)
	}
	if ask(opts, "Delete it too? [y/N] ", false) {
		return found
	}
	return nil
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
