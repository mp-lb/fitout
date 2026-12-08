package apply

import (
	"fmt"
	"strings"

	"github.com/mp-lb/fitout/internal/manifest"
	"github.com/mp-lb/fitout/internal/picker"
	"github.com/mp-lb/fitout/internal/selection"
)

// choose works out which layers this machine wants. It asks about layers it
// has never seen (only those the run is about) and saves the answers.
func choose(layers []*manifest.Layer, opts Options, notes *[]string) (map[string]bool, error) {
	ids := make([]string, len(layers))
	byID := map[string]*manifest.Layer{}
	for i, l := range layers {
		ids[i] = l.ID
		byID[l.ID] = l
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
	chosenList, unseenAll := selection.Resolve(ids, saved)
	chosen := toSet(chosenList)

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
			*notes = append(*notes, fmt.Sprintf("Not chosen yet on this machine, so left out: %s. Run fitout install in a terminal to choose.", strings.Join(waiting, ", ")))
		}
		return chosen, nil
	}
	choices := make([]picker.Choice, 0, len(unseen))
	for _, id := range unseen {
		l := byID[id]
		choices = append(choices, picker.Choice{ID: id, Label: l.Label(), Selected: l.Default})
	}
	picked, err := picker.Pick("Which of these do you want on this machine?", choices)
	if err != nil {
		return nil, err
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
