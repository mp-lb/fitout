package apply

import (
	"fmt"
	"strings"

	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/picker"
	"github.com/mp-lb/fitout/internal/selection"
)

// choose works out which layers this computer wants. It asks about layers it
// has never seen (only those the run is about) and saves the answers. A
// layer named by id in --only counts as chosen. Manual steps that another
// layer needs (a download, a login) are never asked about: the layer that
// needs them brings them in.
func choose(layers []*manifest.Layer, opts Options, notes *[]string) (map[string]bool, error) {
	byID := map[string]*manifest.Layer{}
	needed := map[string]bool{}
	for _, l := range layers {
		byID[l.ID] = l
		for _, n := range l.Needs {
			needed[n] = true
		}
	}
	var ids []string
	for _, l := range layers {
		if !(needed[l.ID] && isUserStep(l)) {
			ids = append(ids, l.ID)
		}
	}
	saved, _, err := selection.Load(opts.SelectionPath)
	if err != nil {
		return nil, err
	}
	if opts.Reselect {
		saved = &selection.Selection{}
	}
	if opts.All {
		saved.Record(ids, ids)
		return toSet(ids), saveUnlessDry(saved, opts)
	}
	var named []string
	for _, id := range ids {
		if namedByID(id, opts.Only) {
			named = append(named, id)
		}
	}
	if len(named) > 0 {
		saved.Record(named, named)
		if err := saveUnlessDry(saved, opts); err != nil {
			return nil, err
		}
	}
	chosenList, unseenAll := selection.Resolve(ids, saved)
	chosen := toSet(chosenList)
	if len(opts.Only) == 0 {
		noteDeclined(ids, chosen, unseenAll, notes)
	}

	var unseen []string
	for _, id := range unseenAll {
		l := byID[id]
		if len(opts.Only) == 0 || matches(id, l.AllTags(), opts.Only) {
			unseen = append(unseen, id)
		}
	}
	if len(unseen) == 0 {
		return chosen, nil
	}
	if opts.Yes || opts.DryRun || !opts.Interactive {
		var waiting []string
		for _, id := range unseen {
			if byID[id].Default {
				chosen[id] = true
			} else {
				waiting = append(waiting, id)
			}
		}
		if len(waiting) > 0 {
			*notes = append(*notes, fmt.Sprintf("Not chosen yet on this computer, so left out: %s. Run fitout install in a terminal to choose.", strings.Join(waiting, ", ")))
		}
		return chosen, nil
	}
	var drivers, others []string
	for _, id := range unseen {
		if byID[id].Hardware != nil {
			drivers = append(drivers, id)
		} else {
			others = append(others, id)
		}
	}
	picked := askDrivers(drivers, byID, opts)
	if len(others) > 0 {
		choices := make([]picker.Choice, 0, len(others))
		for _, id := range others {
			l := byID[id]
			choices = append(choices, picker.Choice{ID: id, Label: l.Label(), Selected: l.Default})
		}
		more, err := picker.Pick(fmt.Sprintf("Which of these %d do you want on this computer?", len(choices)), choices)
		if err != nil {
			return nil, err
		}
		picked = append(picked, more...)
	}
	saved.Record(unseen, picked)
	if err := saved.Save(opts.SelectionPath); err != nil {
		return nil, err
	}
	for _, id := range picked {
		chosen[id] = true
	}
	return chosen, nil
}

// askDrivers asks one question for every driver this computer's hardware
// needs: nobody picks drivers one by one. It returns the drivers chosen.
func askDrivers(drivers []string, byID map[string]*manifest.Layer, opts Options) []string {
	if len(drivers) == 0 {
		return nil
	}
	fmt.Fprintln(opts.Out, "Drivers for this computer's hardware:")
	for _, id := range drivers {
		fmt.Fprintf(opts.Out, "  %s\n", byID[id].Label())
	}
	if ask(opts, "Install the drivers this computer needs? [Y/n] ", true) {
		return drivers
	}
	return nil
}

// noteDeclined names the layers this computer said no to, so a left-out app
// doesn't go unnoticed.
func noteDeclined(ids []string, chosen map[string]bool, unseen []string, notes *[]string) {
	skip := toSet(unseen)
	var declined []string
	for _, id := range ids {
		if !chosen[id] && !skip[id] {
			declined = append(declined, id)
		}
	}
	if len(declined) > 0 {
		*notes = append(*notes, fmt.Sprintf("Declined on this computer: %s. To add one: fitout install --only <id>.", strings.Join(declined, ", ")))
	}
}

func isUserStep(l *manifest.Layer) bool {
	spec := l.Spec
	return spec != nil && spec.Kind == "user"
}

func saveUnlessDry(s *selection.Selection, opts Options) error {
	if opts.DryRun {
		return nil
	}
	return s.Save(opts.SelectionPath)
}

func toSet(ids []string) map[string]bool {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}
