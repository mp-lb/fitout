package apply

import (
	"testing"

	"github.com/mp-lb/fitout/internal/graph"
	"github.com/mp-lb/fitout/internal/kinds"
)

// A login that needs a CLI keeps its place at the end; a download goes first.
func TestUserStepsWithNeedsKeepTheirPlace(t *testing.T) {
	user, sh := kinds.User{}, kinds.Sh{}
	steps := map[string]*Step{
		"download": {ID: "download", Kind: user},
		"cli":      {ID: "cli", Kind: sh},
		"other":    {ID: "other", Kind: sh},
		"login":    {ID: "login", Kind: user, Needs: []string{"cli"}},
		"skills":   {ID: "skills", Kind: sh, Needs: []string{"login"}},
	}
	ids := []string{"cli", "other", "download", "login", "skills"}
	needs := map[string][]string{}
	for id, s := range steps {
		needs[id] = s.Needs
	}
	order, err := graph.Sort(ids, needs, func(id string) int { return rank(nil, steps[id]) })
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"download", "cli", "other", "login", "skills"}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order %v, want %v", order, want)
		}
	}
}
