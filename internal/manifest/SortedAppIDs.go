package manifest

import "sort"

// SortedAppIDs returns app ids in a stable order.
func SortedAppIDs(m *Manifest) []string {
	ids := make([]string, 0, len(m.Apps))
	for id := range m.Apps {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
