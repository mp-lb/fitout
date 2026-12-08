package graph

import (
	"strings"
	"testing"
)

func TestSortPutsNeedsFirstAndKeepsOrder(t *testing.T) {
	needs := map[string][]string{"forum-cli": {"node"}, "node": {"mise"}}
	got, err := Sort([]string{"forum-cli", "pinta", "node", "mise"}, needs, func(string) int { return 0 })
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "pinta,mise,node,forum-cli" {
		t.Fatalf("got %v", got)
	}
}

func TestSortRankBreaksTies(t *testing.T) {
	rank := func(id string) int {
		if id == "download" {
			return -1
		}
		return 0
	}
	got, _ := Sort([]string{"a", "b", "download"}, nil, rank)
	if got[0] != "download" {
		t.Fatalf("got %v", got)
	}
}

func TestSortRejectsCycles(t *testing.T) {
	_, err := Sort([]string{"a", "b"}, map[string][]string{"a": {"b"}, "b": {"a"}}, func(string) int { return 0 })
	if err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("got %v", err)
	}
}
