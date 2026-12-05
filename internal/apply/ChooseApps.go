package apply

import (
	"fmt"

	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/picker"
	"github.com/mp-lb/fitout/internal/platform"
	"github.com/mp-lb/fitout/internal/selection"
)

// ChooseApps works out which apps this run installs and saves new answers.
func ChooseApps(m *manifest.Manifest, os platform.OS, opts Options) ([]string, error) {
	declared := manifest.AppIDsFor(m, os)
	if len(opts.Only) > 0 {
		for _, id := range opts.Only {
			app, ok := m.Apps[id]
			if !ok {
				return nil, fmt.Errorf("unknown app %q", id)
			}
			if !app.AppliesTo(os) {
				return nil, fmt.Errorf("app %q is not used on %s", id, os)
			}
		}
		return opts.Only, nil
	}

	saved, _, err := selection.Load(opts.SelectionPath)
	if err != nil {
		return nil, err
	}
	if opts.Reselect {
		saved = &selection.Selection{}
	}
	if opts.All {
		saved.Record(declared, declared)
		return declared, saved.Save(opts.SelectionPath)
	}

	chosen, unseen := selection.Resolve(declared, saved)
	if len(unseen) == 0 {
		return chosen, nil
	}
	if !opts.Interactive {
		fmt.Fprintf(opts.Out, "Skipping %d app(s) not chosen yet on this machine: %v\n", len(unseen), unseen)
		fmt.Fprintln(opts.Out, "Run `fitout apply` in a terminal to choose, or `fitout apply --all`.")
		return chosen, nil
	}

	choices := make([]picker.Choice, 0, len(unseen))
	for _, id := range unseen {
		choices = append(choices, picker.Choice{ID: id, Label: m.Apps[id].Name})
	}
	picked, err := picker.Pick("Which apps do you want on this machine?", choices)
	if err != nil {
		return nil, err
	}
	saved.Record(unseen, picked)
	if err := saved.Save(opts.SelectionPath); err != nil {
		return nil, err
	}
	return append(chosen, picked...), nil
}
