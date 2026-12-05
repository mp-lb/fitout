package manifest

import (
	"sort"

	"github.com/mp-lb/fitout/internal/platform"
)

// SortedAppIDs returns app ids in a stable order.
func SortedAppIDs(m *Manifest) []string {
	ids := make([]string, 0, len(m.Apps))
	for id := range m.Apps {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// AppIDsFor returns, in a stable order, the ids of apps that apply to os.
func AppIDsFor(m *Manifest, os platform.OS) []string {
	var ids []string
	for _, id := range SortedAppIDs(m) {
		if m.Apps[id].AppliesTo(os) {
			ids = append(ids, id)
		}
	}
	return ids
}
