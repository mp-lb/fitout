package graph

import (
	"fmt"
	"sort"
	"strings"
)

// Sort orders ids so each comes after everything it needs. Needs outside ids
// are ignored. Among ids that are ready at the same time, lower rank goes
// first, then the order given. A cycle is an error naming its members.
func Sort(ids []string, needs map[string][]string, rank func(id string) int) ([]string, error) {
	index := make(map[string]int, len(ids))
	for i, id := range ids {
		index[id] = i
	}
	waiting := make(map[string]int, len(ids))
	dependents := make(map[string][]string)
	for _, id := range ids {
		for _, n := range needs[id] {
			if _, ok := index[n]; ok && n != id {
				waiting[id]++
				dependents[n] = append(dependents[n], id)
			}
		}
	}
	var ready, out []string
	for _, id := range ids {
		if waiting[id] == 0 {
			ready = append(ready, id)
		}
	}
	less := func(a, b string) bool {
		if ra, rb := rank(a), rank(b); ra != rb {
			return ra < rb
		}
		return index[a] < index[b]
	}
	for len(ready) > 0 {
		sort.SliceStable(ready, func(i, j int) bool { return less(ready[i], ready[j]) })
		id := ready[0]
		ready = ready[1:]
		out = append(out, id)
		for _, d := range dependents[id] {
			waiting[d]--
			if waiting[d] == 0 {
				ready = append(ready, d)
			}
		}
	}
	if len(out) < len(ids) {
		var stuck []string
		for _, id := range ids {
			if waiting[id] > 0 {
				stuck = append(stuck, id)
			}
		}
		return nil, fmt.Errorf("needs form a cycle among: %s", strings.Join(stuck, ", "))
	}
	return out, nil
}
