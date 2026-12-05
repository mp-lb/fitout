package selection

// Resolve splits declared app ids into those already chosen and those this
// machine has never been asked about. Saved ids no longer declared are dropped.
func Resolve(declared []string, saved *Selection) (chosen, unseen []string) {
	chosenSet := toSet(saved.Chosen)
	declinedSet := toSet(saved.Declined)
	for _, id := range declared {
		switch {
		case chosenSet[id]:
			chosen = append(chosen, id)
		case !declinedSet[id]:
			unseen = append(unseen, id)
		}
	}
	return chosen, unseen
}

// Record merges answers about asked ids into the selection.
func (s *Selection) Record(asked, picked []string) {
	pickedSet := toSet(picked)
	askedSet := toSet(asked)
	s.Chosen = withoutSet(s.Chosen, askedSet)
	s.Declined = withoutSet(s.Declined, askedSet)
	for _, id := range asked {
		if pickedSet[id] {
			s.Chosen = append(s.Chosen, id)
		} else {
			s.Declined = append(s.Declined, id)
		}
	}
}

func toSet(ids []string) map[string]bool {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}

func withoutSet(ids []string, drop map[string]bool) []string {
	kept := ids[:0:0]
	for _, id := range ids {
		if !drop[id] {
			kept = append(kept, id)
		}
	}
	return kept
}
